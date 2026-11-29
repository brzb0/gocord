package voice

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// RTP constants.
const (
	rtpHeaderLen = 12
	opusPayload  = 0x78
	frameSamples = 960 // 20ms @ 48kHz
	maxUDPPacket = 2048
)

// Packet is one decrypted voice RTP packet. Payload is heap-allocated
// by the decryptor and safe to retain after the handler returns.
// PT is the RTP payload type (120 for Opus audio).
type Packet struct {
	SSRC      uint32
	Sequence  uint16
	Timestamp uint32
	PT        byte
	Payload   []byte
	Received  time.Time
}

// UDPConn is a voice UDP transport with pooled read buffers.
type UDPConn struct {
	conn      *net.UDPConn
	ssrc      uint32
	key       Key
	seq       uint16
	ts        uint32
	writeMu   sync.Mutex
	pool      sync.Pool
	closed    chan struct{}
	closeOnce sync.Once
}

// DialUDP connects to the voice UDP endpoint from Ready.
func DialUDP(ip string, port int, ssrc uint32, key Key) (*UDPConn, error) {
	addr, err := net.ResolveUDPAddr("udp", fmt.Sprintf("%s:%d", ip, port))
	if err != nil {
		return nil, err
	}
	c, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return nil, err
	}
	u := &UDPConn{ssrc: ssrc, key: key, closed: make(chan struct{})}
	u.conn = c
	u.pool.New = func() interface{} { return make([]byte, maxUDPPacket) }
	return u, nil
}

// DiscoverIP performs UDP IP discovery, returning the visible address.
func (u *UDPConn) DiscoverIP() (string, int, error) {
	req := make([]byte, 74)
	binary.BigEndian.PutUint16(req[0:2], 1)
	binary.BigEndian.PutUint16(req[2:4], 70)
	binary.BigEndian.PutUint32(req[4:8], u.ssrc)
	if _, err := u.conn.Write(req); err != nil {
		return "", 0, err
	}
	_ = u.conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	resp := make([]byte, 74)
	n, err := u.conn.Read(resp)
	if err != nil {
		return "", 0, err
	}
	_ = u.conn.SetReadDeadline(time.Time{})
	if n < 74 {
		return "", 0, fmt.Errorf("voice: short discovery response (%d bytes)", n)
	}
	ip := strings.TrimRight(string(resp[8:72]), "\x00")
	port := int(binary.LittleEndian.Uint16(resp[72:74]))
	if ip == "" || port <= 0 || port > 65535 {
		return "", 0, fmt.Errorf("voice: bad discovery response")
	}
	return ip, port, nil
}

func rtpHeader(ssrc uint32, pt byte, seq uint16, ts uint32) []byte {
	h := make([]byte, rtpHeaderLen)
	h[0] = 0x80
	h[1] = pt
	binary.BigEndian.PutUint16(h[2:4], seq)
	binary.BigEndian.PutUint32(h[4:8], ts)
	binary.BigEndian.PutUint32(h[8:12], ssrc)
	return h
}

// sealRTP builds an encrypted RTP packet with the given identity.
func sealRTP(ssrc uint32, pt byte, seq uint16, ts uint32, marker bool, frame []byte, key *Key) ([]byte, error) {
	h := rtpHeader(ssrc, pt, seq, ts)
	if marker {
		h[1] |= 0x80
	}
	return Seal(nil, h, frame, key)
}

// SendOpus sends one 20ms Opus frame, advancing sequence and timestamp.
func (u *UDPConn) SendOpus(frame []byte) error {
	u.writeMu.Lock()
	defer u.writeMu.Unlock()
	select {
	case <-u.closed:
		return fmt.Errorf("voice: udp closed")
	default:
	}
	pkt, err := sealRTP(u.ssrc, opusPayload, u.seq, u.ts, false, frame, &u.key)
	if err != nil {
		return err
	}
	u.seq++
	u.ts += frameSamples
	_, err = u.conn.Write(pkt)
	return err
}

// SendRTP encrypts and sends one RTP packet with caller-managed identity.
// Used for video tracks, which keep their own sequence space and SSRC.
func (u *UDPConn) SendRTP(ssrc uint32, pt byte, seq uint16, ts uint32, marker bool, payload []byte) error {
	if u == nil || u.conn == nil {
		return fmt.Errorf("voice: udp not connected")
	}
	u.writeMu.Lock()
	defer u.writeMu.Unlock()
	select {
	case <-u.closed:
		return fmt.Errorf("voice: udp closed")
	default:
	}
	pkt, err := sealRTP(ssrc, pt, seq, ts, marker, payload, &u.key)
	if err != nil {
		return err
	}
	_, err = u.conn.Write(pkt)
	return err
}

// SendRaw writes an already-built packet (video RTP, RTCP...).
func (u *UDPConn) SendRaw(pkt []byte) error {
	if u == nil || u.conn == nil {
		return fmt.Errorf("voice: udp not connected")
	}
	u.writeMu.Lock()
	defer u.writeMu.Unlock()
	select {
	case <-u.closed:
		return fmt.Errorf("voice: udp closed")
	default:
	}
	_, err := u.conn.Write(pkt)
	return err
}

// Run reads packets until ctx ends or Close is called. Decrypt
// failures are skipped; fatal errors terminate the loop with err
// (nil on clean close). Keepalive runs on its own goroutine so a
// blocked read never delays it. Payload is heap-allocated and safe
// to retain.
func (u *UDPConn) Run(ctx context.Context, onPacket func(Packet), onError func(error)) {
	if onError == nil {
		onError = func(error) {}
	}
	noPacket := onPacket == nil
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		keepalive := []byte{0xC9, 0, 0, 0, 0, 0, 0, 0}
		for {
			select {
			case <-stop:
				return
			case <-ctx.Done():
				return
			case <-u.closed:
				return
			case <-t.C:
				u.writeMu.Lock()
				if u.conn != nil {
					_, _ = u.conn.Write(keepalive)
				}
				u.writeMu.Unlock()
			}
		}
	}()
	for {
		select {
		case <-ctx.Done():
			onError(ctx.Err())
			return
		case <-u.closed:
			onError(nil)
			return
		default:
		}
		buf := u.pool.Get().([]byte)
		_ = u.conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		n, err := u.conn.Read(buf)
		if err != nil {
			u.pool.Put(buf)
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			onError(err)
			return
		}
		if n < 2 {
			u.pool.Put(buf)
			continue
		}
		if buf[1] >= 192 && buf[1] <= 223 {
			u.pool.Put(buf)
			continue
		}
		_, payload, err := Open(buf[:n], &u.key)
		if err != nil {
			u.pool.Put(buf)
			continue
		}
		if noPacket {
			u.pool.Put(buf)
			continue
		}
		onPacket(Packet{
			PT:        buf[1] & 0x7F,
			SSRC:      binary.BigEndian.Uint32(buf[8:12]),
			Sequence:  binary.BigEndian.Uint16(buf[2:4]),
			Timestamp: binary.BigEndian.Uint32(buf[4:8]),
			Payload:   payload,
			Received:  time.Now(),
		})
		u.pool.Put(buf)
	}
}

// Close shuts the UDP transport down.
func (u *UDPConn) Close() {
	u.closeOnce.Do(func() { close(u.closed) })
	if u.conn != nil {
		_ = u.conn.Close()
	}
}
