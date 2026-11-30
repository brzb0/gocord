package voice

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// PacketHandler receives decrypted voice packets.
type PacketHandler func(Packet)

// VideoPacketHandler receives decrypted video RTP payloads.
// Codec/Keyframe come from DepacketizeVideo; call it with the
// payload types your session uses (defaults 101 H264 / 102 VP8).
type VideoPacketHandler func(VideoPacketRaw)

// VideoPacketRaw is one decrypted video RTP packet.
type VideoPacketRaw struct {
	SSRC      uint32
	Sequence  uint16
	Timestamp uint32
	PT        byte
	Payload   []byte
	Received  time.Time
}

// Client is one voice connection: gateway plus UDP transport.
type Client struct {
	gw         *GatewayConn
	udp        *UDPConn
	ssrc       uint32
	serverID   string
	onPacket   PacketHandler
	onVideo    VideoPacketHandler
	onSpeaking func(Speaking)
	dave       atomic.Pointer[DAVE]
	once       sync.Once
}

// VoiceConfig carries the credentials from VOICE_SERVER_UPDATE and
// VOICE_STATE_UPDATE. UserID is the bot/user that is connecting.
type VoiceConfig struct {
	Endpoint  string
	ServerID  string
	UserID    string
	SessionID string
	Token     string
}

// Dial connects the voice gateway, negotiates UDP and returns a ready Client.
func Dial(ctx context.Context, cfg VoiceConfig, onPacket PacketHandler, onSpeaking func(Speaking)) (*Client, error) {
	wsURL, err := DialVoiceGateway(cfg.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("voice dial: bad endpoint: %w", err)
	}
	return dialWithURL(ctx, wsURL, cfg, onPacket, onSpeaking)
}

// dialWithURL is Dial with an explicit websocket URL (lets tests use ws://).
func dialWithURL(ctx context.Context, wsURL string, cfg VoiceConfig, onPacket PacketHandler, onSpeaking func(Speaking)) (*Client, error) {
	c := &Client{serverID: cfg.ServerID, onPacket: onPacket, onSpeaking: onSpeaking}
	// Synchronous handshake: Connect only reads Hello, so Ready and the
	// session description are consumed here before Run starts dispatching.
	gw, err := Connect(ctx, wsURL, cfg.ServerID, cfg.UserID, cfg.SessionID, cfg.Token, false, Callbacks{
		OnSpeaking: func(s Speaking) {
			if onSpeaking != nil {
				onSpeaking(s)
			}
		},
	})
	if err != nil {
		return nil, fmt.Errorf("voice dial: gateway connect: %w", err)
	}
	c.gw = gw
	hctx, hcancel := context.WithTimeout(ctx, 15*time.Second)
	defer hcancel()
	r, err := c.awaitReady(hctx)
	if err != nil {
		gw.Close()
		return nil, fmt.Errorf("voice dial: waiting for ready: %w", err)
	}
	if len(r.Modes) == 0 {
		gw.Close()
		return nil, fmt.Errorf("voice: no encryption modes offered")
	}
	mode := ""
	for _, m := range r.Modes {
		if m == ModeSuffix {
			mode = m
		}
	}
	if mode == "" {
		gw.Close()
		return nil, fmt.Errorf("voice dial: no common encryption mode (got %v)", r.Modes)
	}
	udp, err := DialUDP(r.IP, r.Port, r.SSRC, Key{})
	if err != nil {
		gw.Close()
		return nil, fmt.Errorf("voice dial: udp dial %s:%d: %w", r.IP, r.Port, err)
	}
	c.udp = udp
	c.ssrc = r.SSRC
	addr, port, err := udp.DiscoverIP()
	if err != nil {
		c.Close()
		return nil, fmt.Errorf("voice dial: udp discovery: %w", err)
	}
	if err := gw.SendSelectProtocol(addr, port, mode); err != nil {
		c.Close()
		return nil, fmt.Errorf("voice dial: select protocol: %w", err)
	}
	sctx, scancel := context.WithTimeout(ctx, 15*time.Second)
	defer scancel()
	s, err := c.awaitSessionDescription(sctx)
	if err != nil {
		c.Close()
		return nil, fmt.Errorf("voice dial: waiting for session description: %w", err)
	}
	if s.Mode != ModeSuffix {
		c.Close()
		return nil, fmt.Errorf("voice dial: unsupported session mode %q", s.Mode)
	}
	key, err := KeyFromBytes(s.SecretKey)
	if err != nil {
		c.Close()
		return nil, fmt.Errorf("voice dial: bad session key: %w", err)
	}
	udp.key = key
	return c, nil
}

// awaitReady reads envelopes until Ready arrives, answering heartbeats.
func (c *Client) awaitReady(ctx context.Context) (Ready, error) {
	var r Ready
	for {
		e, err := c.gw.readCtx(ctx)
		if err != nil {
			return r, err
		}
		switch e.Op {
		case OpReady:
			if err := json.Unmarshal(e.D, &r); err != nil {
				return r, err
			}
			return r, nil
		case OpHeartbeat:
			_ = c.gw.write(OpHeartbeat, map[string]int64{"t": time.Now().UnixMilli()})
		case OpHeartbeatACK:
		default:
		}
	}
}

// awaitSessionDescription reads envelopes until the session description.
func (c *Client) awaitSessionDescription(ctx context.Context) (SessionDescription, error) {
	var s SessionDescription
	for {
		e, err := c.gw.readCtx(ctx)
		if err != nil {
			return s, err
		}
		switch e.Op {
		case OpSessionDesc:
			if err := json.Unmarshal(e.D, &s); err != nil {
				return s, err
			}
			return s, nil
		case OpHeartbeat:
			_ = c.gw.write(OpHeartbeat, map[string]int64{"t": time.Now().UnixMilli()})
		case OpHeartbeatACK:
		default:
		}
	}
}

// SetSpeaking announces voice activity (true = speaking).
func (c *Client) SetSpeaking(speaking bool) error {
	if c == nil || c.gw == nil {
		return fmt.Errorf("voice: not connected")
	}
	v := 0
	if speaking {
		v = 1
	}
	return c.gw.SendSpeaking(v, 0, c.ssrc)
}

// SetVideoHandler receives decrypted non-audio RTP (see VideoPacketRaw).
// Video SSRCs differ from the audio SSRC the connection was dialed with.
func (c *Client) SetVideoHandler(h VideoPacketHandler) { c.onVideo = h }

// SendOpus sends one 20ms Opus frame.
func (c *Client) SendOpus(frame []byte) error {
	if c == nil || c.udp == nil {
		return fmt.Errorf("voice: not connected")
	}
	return c.udp.SendOpus(frame)
}

// SendRaw writes a prebuilt packet (video RTP, RTCP...).
func (c *Client) SendRaw(pkt []byte) error {
	return c.udp.SendRaw(pkt)
}

// route demultiplexes decrypted packets by RTP payload type:
// opus (PT 120) is audio, anything else goes to the video handler.
// SSRC is informational here; DAVE joins map SSRC to sender instead.
func (c *Client) route(p Packet) {
	if c.dave.Load() != nil {
		c.routeDAVE(p)
		return
	}
	if p.PT == opusPayload {
		if c.onPacket != nil {
			c.onPacket(p)
		}
		return
	}
	if c.onVideo != nil {
		c.onVideo(VideoPacketRaw{SSRC: p.SSRC, Sequence: p.Sequence, Timestamp: p.Timestamp, PT: p.PT, Payload: p.Payload, Received: p.Received})
	}
}

// routeDAVE decrypts with the DAVE session before dispatching.
// Unknown SSRCs and undecryptable frames are dropped. Video is decoded
// with the per-SSRC codec when known, else the session default with
// VP9/H264 fallbacks (cached per SSRC on first success).
func (c *Client) routeDAVE(p Packet) {
	d := c.dave.Load()
	if d == nil {
		return
	}
	if p.PT == opusPayload {
		if c.onPacket == nil {
			return
		}
		plain, err := d.UnprotectAudio(p.SSRC, p.Payload)
		if err != nil {
			return
		}
		p.Payload = plain
		c.onPacket(p)
		return
	}
	if c.onVideo == nil {
		return
	}
	plain, err := d.UnprotectVideo(p.SSRC, p.Payload, nil)
	if err != nil {
		return
	}
	c.onVideo(VideoPacketRaw{SSRC: p.SSRC, Sequence: p.Sequence, Timestamp: p.Timestamp, PT: p.PT, Payload: plain, Received: p.Received})
}

// SetDAVE enables godave end-to-end encryption on this connection
// (nil disables it). With DAVE active, send pre-encrypted frames via
// DAVE.ProtectAudio/ProtectVideo and route() delivers decrypted payloads.
func (c *Client) SetDAVE(d *DAVE) { c.dave.Store(d) }

// DAVE returns the active DAVE session, if any.
func (c *Client) DAVE() *DAVE { return c.dave.Load() }

// Run starts the gateway heartbeat loop and the UDP read loop.
// onError is called at most once even if both halves fail.
func (c *Client) Run(ctx context.Context, onError func(error)) {
	once := func(err error) { c.once.Do(func() { onError(err) }) }
	go c.gw.Run(ctx, once)
	c.udp.Run(ctx, c.route, once)
}

// Close shuts the voice connection down.
func (c *Client) Close() {
	if c.udp != nil {
		c.udp.Close()
	}
	if c.gw != nil {
		c.gw.Close()
	}
}
