package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

const defaultGatewayURL = "wss://gateway.discord.gg"

// fatalCloseCodes are gateway close codes that will never succeed on retry
// (bad token, disallowed intents, ...). They abort Run immediately.
var fatalCloseCodes = map[int]bool{
	4004: true, // authentication failed
	4010: true, // invalid shard
	4011: true, // sharding required
	4012: true, // invalid API version
	4013: true, // invalid intent
	4014: true, // disallowed intent
}

// fatalGatewayError aborts Conn.Run without reconnecting.
type fatalGatewayError struct {
	code int
	text string
}

func (e *fatalGatewayError) Error() string {
	return fmt.Sprintf("gateway: fatal close %d: %s", e.code, e.text)
}

// validGatewayURL rejects non-wss URLs and hosts outside Discord's
// infrastructure so a malicious redirect cannot steal the bot token.
func validGatewayURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "wss" || u.User != nil || u.Host == "" {
		return false
	}
	// Resume/gateway URLs live under gateway.discord.gg. Nothing else
	// needs to receive the bot token.
	h := strings.ToLower(u.Hostname())
	return h == "gateway.discord.gg" || strings.HasSuffix(h, ".gateway.discord.gg")
}

// Conn is a single shard gateway connection.
type Conn struct {
	token   string // raw token, never the "Bot "-prefixed form
	intents int
	shard   *[2]int
	dialURL string
	disp    *Dispatcher

	mu           sync.Mutex // guards ws, sessionID, resumeURL
	writeMu      sync.Mutex // serializes all websocket writes (gorilla allows one writer)
	ws           *websocket.Conn
	seq          atomic.Int64
	sessionID    string
	resumeURL    string
	closed       chan struct{}
	closeOnce    sync.Once
	heartbeatAck atomic.Bool
}

// NewConn creates a shard connection (use Manager for multi-shard).
// token must be the raw token without the "Bot " prefix.
func NewConn(token, gatewayURL string, intents int, shard *[2]int, disp *Dispatcher) *Conn {
	c := &Conn{token: token, intents: intents, shard: shard, dialURL: gatewayURL, disp: disp, closed: make(chan struct{})}
	c.heartbeatAck.Store(true)
	return c
}

func (c *Conn) Seq() int { return int(c.seq.Load()) }

func (c *Conn) writeFrame(v interface{}) error {
	c.mu.Lock()
	ws := c.ws
	c.mu.Unlock()
	if ws == nil {
		return fmt.Errorf("gateway: not connected")
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_ = ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return ws.WriteJSON(v)
}

func (c *Conn) send(op int, data interface{}) error {
	return c.writeFrame(struct {
		Op int         `json:"op"`
		D  interface{} `json:"d"`
	}{Op: op, D: data})
}

func (c *Conn) closeWS() {
	c.mu.Lock()
	if c.ws != nil {
		_ = c.ws.Close()
	}
	c.mu.Unlock()
}

func (c *Conn) Close() {
	c.closeOnce.Do(func() { close(c.closed) })
	c.closeWS()
}

// Run connects and processes events until ctx is done. It auto-reconnects
// with resume on transient failures.
func (c *Conn) Run(ctx context.Context) error {
	backoff := time.Second
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.closed:
			return nil
		default:
		}
		err := c.runOnce(ctx)
		var fatal *fatalGatewayError
		if errors.As(err, &fatal) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.closed:
			return nil
		case <-time.After(backoff):
		}
		if err != nil {
			if backoff < 30*time.Second {
				backoff *= 2
			}
			continue
		}
		backoff = time.Second
	}
}

func (c *Conn) gatewayURL() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.sessionID != "" && c.resumeURL != "" {
		if validGatewayURL(c.resumeURL) {
			return c.resumeURL
		}
		// Drop malicious/invalid resume URLs instead of dialing them.
		c.resumeURL = ""
	}
	if validGatewayURL(c.dialURL) {
		return c.dialURL
	}
	return defaultGatewayURL
}

func (c *Conn) runOnce(ctx context.Context) error {
	dialer := websocket.DefaultDialer
	ws, _, err := dialer.DialContext(ctx, c.gatewayURL()+"?v=10&encoding=json", nil)
	if err != nil {
		return err
	}
	ws.SetReadLimit(2 << 20)
	c.mu.Lock()
	c.ws = ws
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.ws = nil
		c.mu.Unlock()
		_ = ws.Close()
	}()
	// First message must be Hello.
	_ = ws.SetReadDeadline(time.Now().Add(30 * time.Second))
	_, raw, err := ws.ReadMessage()
	if err != nil {
		c.staleSession(err)
		return classifyWSError(err)
	}
	var env Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return err
	}
	if env.Op != OpHello {
		return fmt.Errorf("gateway: expected hello, got op %d", env.Op)
	}
	var hello Hello
	if err := json.Unmarshal(env.D, &hello); err != nil {
		return err
	}
	readTimeout := time.Duration(hello.HeartbeatInterval)*3*time.Millisecond + 5*time.Second
	if readTimeout < 30*time.Second {
		readTimeout = 30 * time.Second
	}
	// Heartbeat loop.
	hbCtx, hbCancel := context.WithCancel(ctx)
	defer hbCancel()
	go c.heartbeatLoop(hbCtx, hello.HeartbeatInterval)
	c.heartbeatAck.Store(true)
	// Identify or resume.
	c.mu.Lock()
	session := c.sessionID
	c.mu.Unlock()
	if session != "" {
		if err := c.send(OpResume, Resume{Token: c.token, SessionID: session, Seq: c.Seq()}); err != nil {
			return err
		}
	} else {
		id := Identify{Token: c.token, Intents: c.intents, Properties: IdentifyProperties{OS: runtime.GOOS, Browser: "gocord", Device: "gocord"}}
		if c.shard != nil {
			id.Shard = c.shard
		}
		if err := c.send(OpIdentify, id); err != nil {
			return err
		}
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.closed:
			return nil
		default:
		}
		_ = ws.SetReadDeadline(time.Now().Add(readTimeout))
		_, raw, err := ws.ReadMessage()
		if err != nil {
			c.staleSession(err)
			return classifyWSError(err)
		}
		var e Envelope
		if err := json.Unmarshal(raw, &e); err != nil {
			continue
		}
		switch e.Op {
		case OpDispatch:
			if e.S != nil {
				c.seq.Store(int64(*e.S))
			}
			if e.T == "READY" {
				var r Ready
				_ = json.Unmarshal(e.D, &r)
				c.mu.Lock()
				c.sessionID = r.SessionID
				if r.ResumeGatewayURL != "" {
					c.resumeURL = r.ResumeGatewayURL
				}
				c.mu.Unlock()
			}
			if e.T == "RESUMED" {
				// resume ok
			}
			c.disp.dispatch(ctx, e.T, e.D)
		case OpHeartbeat:
			_ = c.send(OpHeartbeat, c.Seq())
		case OpReconnect:
			return fmt.Errorf("gateway: reconnect requested")
		case OpInvalidSession:
			var resumable bool
			_ = json.Unmarshal(e.D, &resumable)
			if !resumable {
				c.mu.Lock()
				c.sessionID = ""
				c.resumeURL = ""
				c.mu.Unlock()
				c.seq.Store(0)
			}
			return fmt.Errorf("gateway: invalid session")
		case OpHeartbeatACK:
			c.heartbeatAck.Store(true)
		}
	}
}

// staleSession reports whether err is a close code that requires a fresh
// session (4007 invalid seq, 4009 timed out): reconnect, but do not resume.
func (c *Conn) staleSession(err error) bool {
	var closeErr *websocket.CloseError
	if errors.As(err, &closeErr) && (closeErr.Code == 4007 || closeErr.Code == 4009) {
		c.mu.Lock()
		c.sessionID = ""
		c.resumeURL = ""
		c.mu.Unlock()
		c.seq.Store(0)
		return true
	}
	return false
}

// classifyWSError turns fatal close codes into non-retryable errors.
func classifyWSError(err error) error {
	var closeErr *websocket.CloseError
	if errors.As(err, &closeErr) {
		if fatalCloseCodes[closeErr.Code] {
			return &fatalGatewayError{code: closeErr.Code, text: closeErr.Text}
		}
	}
	return err
}

func (c *Conn) heartbeatLoop(ctx context.Context, intervalMs int) {
	if intervalMs <= 0 {
		return
	}
	t := time.NewTicker(time.Duration(intervalMs) * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.closed:
			return
		case <-t.C:
			if !c.heartbeatAck.Load() {
				// Gateway stopped ACKing: force a reconnect via resume.
				c.closeWS()
				return
			}
			c.heartbeatAck.Store(false)
			if err := c.send(OpHeartbeat, c.Seq()); err != nil {
				return
			}
		}
	}
}
