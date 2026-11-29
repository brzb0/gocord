package voice

import (
	"fmt"
	"sync"

	"github.com/pion/rtcp"
	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
)

// Video payload types (negotiated per session; defaults match Discord).
const (
	VideoPTH264 = 101
	VideoPTVP8  = 102
)

// maxFragBuf caps FU-A reassembly: a peer that never sends the end
// fragment cannot grow memory without bound.
const maxFragBuf = 4 << 20

// VideoPacket is one depacketized video payload unit.
type VideoPacket struct {
	SSRC      uint32
	Timestamp uint32
	Codec     string // "H264" or "VP8"
	Payload   []byte
	Keyframe  bool
}

// VideoTrack sends and receives one video stream over a voice UDPConn.
// Encoding/decoding stays with the caller (e.g. ffmpeg); this handles
// RTP packetization, depacketization and keyframe requests.
type VideoTrack struct {
	udp   *UDPConn
	ssrc  uint32
	seq   uint16
	mu    sync.Mutex
	h264  codecs.H264Payloader
	vp8   codecs.VP8Payloader
	fuMu  sync.Mutex
	fuBuf []byte
	fuSeq uint16
}

func (t *VideoTrack) sendPayloads(payloads [][]byte, timestamp uint32, payloadType uint8) error {
	if t == nil || t.udp == nil {
		return fmt.Errorf("voice: no udp transport")
	}
	if t.udp == nil {
		return fmt.Errorf("voice: no udp transport")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for i, p := range payloads {
		if err := t.udp.SendRTP(t.ssrc, payloadType, t.seq, timestamp, i == len(payloads)-1, p); err != nil {
			return err
		}
		t.seq++
	}
	return nil
}

// NewVideoTrack creates a sender/receiver bound to a UDP transport.
// ssrc must differ from the audio SSRC (use ssrc+1 by convention).
func NewVideoTrack(udp *UDPConn, ssrc uint32) *VideoTrack {
	return &VideoTrack{udp: udp, ssrc: ssrc}
}

// SendH264 packetizes one H264 NAL unit (marker set on last packet).
func (t *VideoTrack) SendH264(nalu []byte, timestamp uint32, payloadType uint8) error {
	if payloadType == 0 {
		payloadType = VideoPTH264
	}
	t.mu.Lock()
	pkts := t.h264.Payload(1200, nalu)
	t.mu.Unlock()
	return t.sendPayloads(pkts, timestamp, payloadType)
}

// SendVP8 packetizes one VP8 frame.
func (t *VideoTrack) SendVP8(frame []byte, timestamp uint32, payloadType uint8) error {
	if payloadType == 0 {
		payloadType = VideoPTVP8
	}
	t.mu.Lock()
	pkts := t.vp8.Payload(1200, frame)
	t.mu.Unlock()
	return t.sendPayloads(pkts, timestamp, payloadType)
}

// AssembleH264 reassembles a fragmented (FU-A) NAL unit. seq is the
// RTP sequence number: gaps reset the buffer instead of corrupting output.
// Single NAL units pass through. Returns the complete unit and true only
// when a full NALU is ready. Fragments are capped at maxFragBuf.
func (t *VideoTrack) AssembleH264(payload []byte, seq uint16) (complete []byte, ok bool) {
	if len(payload) < 2 {
		return nil, false
	}
	if payload[0]&0x1F != 28 {
		return payload, true
	}
	start := payload[1]&0x80 != 0
	end := payload[1]&0x40 != 0
	header := (payload[0] & 0xE0) | (payload[1] & 0x1F)
	t.fuMu.Lock()
	defer t.fuMu.Unlock()
	if start {
		t.fuBuf = append(t.fuBuf[:0], header)
		t.fuBuf = append(t.fuBuf, payload[2:]...)
		t.fuSeq = seq
		return nil, false
	}
	if len(t.fuBuf) == 0 || seq != t.fuSeq+1 {
		t.fuBuf = t.fuBuf[:0]
		return nil, false
	}
	if len(t.fuBuf)+len(payload)-2 > maxFragBuf {
		t.fuBuf = t.fuBuf[:0]
		return nil, false
	}
	t.fuBuf = append(t.fuBuf, payload[2:]...)
	t.fuSeq = seq
	if !end {
		return nil, false
	}
	out := append([]byte(nil), t.fuBuf...)
	t.fuBuf = t.fuBuf[:0]
	return out, true
}

// IsH264Keyframe reports whether a reassembled NAL unit is an IDR frame.
// RTP timestamps use the 90 kHz clock.
func IsH264Keyframe(nalu []byte) bool {
	return len(nalu) > 0 && nalu[0]&0x1F == 5
}

// DepacketizeVideo parses a raw RTP video packet by payload type.
func DepacketizeVideo(raw []byte, h264PT, vp8PT uint8) (*VideoPacket, error) {
	var rp rtp.Packet
	if err := rp.Unmarshal(raw); err != nil {
		return nil, err
	}
	out := &VideoPacket{SSRC: rp.SSRC, Timestamp: rp.Timestamp}
	switch rp.PayloadType {
	case h264PT:
		out.Codec = "H264"
		out.Payload = rp.Payload
	case vp8PT:
		out.Codec = "VP8"
		var v codecs.VP8Packet
		if _, err := v.Unmarshal(rp.Payload); err != nil {
			return nil, fmt.Errorf("voice/video: vp8 depacketize: %w", err)
		}
		out.Payload = v.Payload
		out.Keyframe = v.S != 0
	default:
		return nil, fmt.Errorf("voice/video: unknown payload type %d", rp.PayloadType)
	}
	return out, nil
}

// RequestKeyframe asks the sender for a keyframe (RTCP PLI).
func (t *VideoTrack) RequestKeyframe(mediaSSRC uint32) error {
	if t == nil || t.udp == nil {
		return fmt.Errorf("voice: no udp transport")
	}
	pli := &rtcp.PictureLossIndication{SenderSSRC: t.ssrc, MediaSSRC: mediaSSRC}
	raw, err := pli.Marshal()
	if err != nil {
		return err
	}
	return t.udp.SendRaw(raw)
}
