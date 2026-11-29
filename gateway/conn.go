package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// Conn is a single shard gateway connection.
type Conn struct {
	token   string
	intents int
	shard   *[2]int
	dialURL string
	disp    *Dispatcher

	mu           sync.Mutex
	ws           *websocket.Conn
	seq          atomic.Int64
	sessionID    string
	resumeURL    string
	closed       chan struct{}
	closeOnce    sync.Once
	heartbeatAck atomic.Bool
}

// NewConn creates a shard connection (use Manager for multi-shard).
func NewConn(token, gatewayURL string, intents int, shard *[2]int, disp *Dispatcher) *Conn {
	return &Conn{token: token, intents: intents, shard: shard, dialURL: gatewayURL, disp: disp, closed: make(chan struct{})}
}

func (c *Conn) Seq() int { return int(c.seq.Load()) }

func (c *Conn) send(op int, data interface{}) error {
	c.mu.Lock()
	ws := c.ws
	c.mu.Unlock()
	if ws == nil {
		return fmt.Errorf("gateway: not connected")
	}
	return ws.WriteJSON(map[string]interface{}{"op": op, "d": data})
}

func (c *Conn) Close() {
	c.closeOnce.Do(func() { close(c.closed) })
	c.mu.Lock()
	if c.ws != nil {
		_ = c.ws.Close()
	}
	c.mu.Unlock()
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
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.closed:
			return nil
		default:
		}
		if err != nil {
			time.Sleep(backoff)
			if backoff < 30*time.Second {
				backoff *= 2
			}
			continue
		}
		backoff = time.Second
	}
}

func (c *Conn) runOnce(ctx context.Context) error {
	url := c.dialURL
	if c.resumeURL != "" && c.sessionID != "" {
		url = c.resumeURL
	}
	dialer := websocket.DefaultDialer
	ws, _, err := dialer.DialContext(ctx, url+"?v=10&encoding=json", nil)
	if err != nil {
		return err
	}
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
	_, raw, err := ws.ReadMessage()
	if err != nil {
		return err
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
	// Heartbeat loop.
	hbCtx, hbCancel := context.WithCancel(ctx)
	defer hbCancel()
	go c.heartbeatLoop(hbCtx, ws, hello.HeartbeatInterval)
	// Identify or resume.
	if c.sessionID != "" {
		if err := c.send(OpResume, Resume{Token: c.token, SessionID: c.sessionID, Seq: c.Seq()}); err != nil {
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
		_, raw, err := ws.ReadMessage()
		if err != nil {
			return err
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
				c.sessionID = r.SessionID
				if r.ResumeGatewayURL != "" {
					c.resumeURL = r.ResumeGatewayURL
				}
			}
			if e.T == "RESUMED" {
				// resume ok
			}
			c.disp.dispatch(ctx, e.T, e.D)
		case OpHeartbeat:
			_ = ws.WriteJSON(map[string]interface{}{"op": OpHeartbeat, "d": c.Seq()})
		case OpReconnect:
			return fmt.Errorf("gateway: reconnect requested")
		case OpInvalidSession:
			var resumable bool
			_ = json.Unmarshal(e.D, &resumable)
			if !resumable {
				c.sessionID = ""
				c.resumeURL = ""
			}
			return fmt.Errorf("gateway: invalid session")
		case OpHeartbeatACK:
			c.heartbeatAck.Store(true)
		}
	}
}

func (c *Conn) heartbeatLoop(ctx context.Context, ws *websocket.Conn, intervalMs int) {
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
			_ = ws.WriteJSON(map[string]interface{}{"op": OpHeartbeat, "d": c.Seq()})
		}
	}
}
