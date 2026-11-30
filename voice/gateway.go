package voice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// Callbacks receive voice gateway events. All run on the read loop;
// handlers must not block.
type Callbacks struct {
	OnReady              func(Ready)
	OnSessionDescription func(SessionDescription)
	OnSpeaking           func(Speaking)
}

// GatewayConn is one voice-gateway websocket connection.
type GatewayConn struct {
	serverID  string
	userID    string
	sessionID string
	token     string
	dialHost  string
	cb        Callbacks

	mu          sync.Mutex
	writeMu     sync.Mutex
	readMu      sync.Mutex
	ws          *websocket.Conn
	resumed     atomic.Bool
	heartbeatMs float64
	closed      chan struct{}
	closeOnce   sync.Once
}

// DialVoiceGateway connects to a voice endpoint like "euw123.discord.gg:80".
// The host is validated (no userinfo, path, query or whitespace) since the
// gateway token is sent to it; the endpoint itself arrives over the
// authenticated main gateway, so this is defense in depth.
func DialVoiceGateway(dialURL string) (string, error) {
	if strings.Contains(dialURL, "://") {
		return "", fmt.Errorf("voice: endpoint must be a bare host[:port], got %q", dialURL)
	}
	host := strings.TrimSpace(dialURL)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.TrimSuffix(host, "/")
	if host == "" || strings.ContainsAny(host, "@/ :?#\t\r\n") {
		return "", fmt.Errorf("voice: bad endpoint %q", dialURL)
	}
	for _, r := range host {
		if !(r == '.' || r == '-' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return "", fmt.Errorf("voice: bad endpoint %q", dialURL)
		}
	}
	return "wss://" + host + "/?v=4", nil
}

// Connect opens the voice gateway and completes identify/resume.
func Connect(ctx context.Context, wsURL, serverID, userID, sessionID, token string, resume bool, cb Callbacks) (*GatewayConn, error) {
	dialer := websocket.DefaultDialer
	ws, _, err := dialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return nil, err
	}
	c := &GatewayConn{
		serverID: serverID, userID: userID, sessionID: sessionID,
		token: token, dialHost: wsURL, cb: cb, ws: ws,
		closed: make(chan struct{}),
	}
	h, err := c.hello(ctx)
	if err != nil {
		_ = ws.Close()
		return nil, err
	}
	if h.HeartbeatInterval <= 0 {
		h.HeartbeatInterval = 45000
	}
	c.heartbeatMs = h.HeartbeatInterval
	if resume {
		if err := c.write(OpResume, Resume{ServerID: serverID, Session: sessionID, Token: token}); err != nil {
			_ = ws.Close()
			return nil, err
		}
	} else {
		if err := c.write(OpIdentify, Identify{ServerID: serverID, UserID: userID, Session: sessionID, Token: token}); err != nil {
			_ = ws.Close()
			return nil, err
		}
	}
	return c, nil
}

func (c *GatewayConn) write(op int, v interface{}) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	c.mu.Lock()
	ws := c.ws
	c.mu.Unlock()
	if ws == nil {
		return fmt.Errorf("voice: not connected")
	}
	_ = ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return ws.WriteJSON(map[string]interface{}{"op": op, "d": v})
}

// read takes a single in-flight read at a time so a timed-out
// handshake cannot leave a second goroutine blocked in ReadMessage.
func (c *GatewayConn) read() (Envelope, error) {
	c.readMu.Lock()
	defer c.readMu.Unlock()
	c.mu.Lock()
	ws := c.ws
	c.mu.Unlock()
	if ws == nil {
		return Envelope{}, fmt.Errorf("voice: not connected")
	}
	_ = ws.SetReadDeadline(time.Now().Add(60 * time.Second))
	_, raw, err := ws.ReadMessage()
	if err != nil {
		return Envelope{}, err
	}
	var e Envelope
	if err := json.Unmarshal(raw, &e); err != nil {
		return Envelope{}, err
	}
	return e, nil
}

func (c *GatewayConn) readCtx(ctx context.Context) (Envelope, error) {
	type res struct {
		e   Envelope
		err error
	}
	ch := make(chan res, 1)
	go func() {
		e, err := c.read()
		ch <- res{e, err}
	}()
	select {
	case <-ctx.Done():
		return Envelope{}, ctx.Err()
	case r := <-ch:
		return r.e, r.err
	}
}

func (c *GatewayConn) hello(ctx context.Context) (Hello, error) {
	var h Hello
	e, err := c.readCtx(ctx)
	if err != nil {
		return h, err
	}
	if e.Op != OpHello {
		return h, fmt.Errorf("voice: expected hello, got op %d", e.Op)
	}
	if err := json.Unmarshal(e.D, &h); err != nil {
		return h, err
	}
	return h, nil
}

// SendSpeaking announces speaking state (1 = voice, 0 = silent).
func (c *GatewayConn) SendSpeaking(speaking int, delay int, ssrc uint32) error {
	return c.write(OpSpeaking, Speaking{Speaking: speaking, Delay: delay, SSRC: ssrc})
}

// SendSelectProtocol selects the UDP transport after IP discovery.
func (c *GatewayConn) SendSelectProtocol(address string, port int, mode string) error {
	return c.write(OpSelectProtocol, SelectProtocol{Protocol: "udp", Data: ProtocolData{Address: address, Port: port, Mode: mode}})
}

// FatalError is a non-retryable voice gateway failure (bad auth, kicked).
type FatalError struct{ Code int }

func (e *FatalError) Error() string { return fmt.Sprintf("voice: fatal close %d", e.Code) }

func classifyVoiceError(err error) error {
	var ce *websocket.CloseError
	if errors.As(err, &ce) {
		if fatalCloseCodes[ce.Code] {
			return &FatalError{Code: ce.Code}
		}
	}
	return err
}

// Run processes gateway messages until ctx ends or the connection drops.
// A dedicated reader feeds events while heartbeats run on their own
// ticker, so a blocked read can never delay a beat. Missed ACKs and
// fatal close codes terminate the connection.
func (c *GatewayConn) Run(ctx context.Context, onClose func(error)) {
	acked := true
	interval := time.Duration(c.heartbeatMs * float64(time.Millisecond))
	if interval <= 0 {
		interval = 45 * time.Second
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	type incoming struct {
		e   Envelope
		err error
	}
	reads := make(chan incoming)
	stopReader := make(chan struct{})
	defer close(stopReader)
	go func() {
		for {
			e, err := c.read()
			select {
			case reads <- incoming{e, err}:
			case <-stopReader:
				return
			}
			if err != nil {
				return
			}
		}
	}()
	for {
		select {
		case <-ctx.Done():
			onClose(ctx.Err())
			return
		case <-c.closed:
			onClose(nil)
			return
		case <-t.C:
			if !acked {
				onClose(fmt.Errorf("voice: missed heartbeat ack"))
				return
			}
			acked = false
			if err := c.write(OpHeartbeat, map[string]int64{"t": time.Now().UnixMilli()}); err != nil {
				onClose(err)
				return
			}
		case m := <-reads:
			if m.err != nil {
				onClose(classifyVoiceError(m.err))
				return
			}
			e := m.e
			switch e.Op {
			case OpHeartbeatACK:
				acked = true
			case OpHeartbeat:
				_ = c.write(OpHeartbeat, map[string]int64{"t": time.Now().UnixMilli()})
			case OpReady:
				var r Ready
				if err := json.Unmarshal(e.D, &r); err == nil && c.cb.OnReady != nil {
					c.cb.OnReady(r)
				}
			case OpSessionDesc:
				var s SessionDescription
				if err := json.Unmarshal(e.D, &s); err == nil && c.cb.OnSessionDescription != nil {
					c.cb.OnSessionDescription(s)
				}
			case OpSpeaking:
				var s Speaking
				if err := json.Unmarshal(e.D, &s); err == nil && c.cb.OnSpeaking != nil {
					c.cb.OnSpeaking(s)
				}
			case OpResumed:
				c.resumed.Store(true)
			}
		}
	}
}

// Close shuts the connection down.
func (c *GatewayConn) Close() {
	c.closeOnce.Do(func() { close(c.closed) })
	c.mu.Lock()
	if c.ws != nil {
		_ = c.ws.Close()
	}
	c.mu.Unlock()
}
