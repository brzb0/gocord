package voice

import (
	"context"
	"io"
	"time"
)

// FrameSource yields Opus frames (nominally 20 ms each) until io.EOF.
// Implementations must be safe for single-goroutine use by the sender.
type FrameSource interface {
	NextFrame() ([]byte, error)
}

// Passthrough replays pre-encoded Opus frames with zero decode cost.
// Ideal for music bots serving .ogg Opus files via OggReader.
type Passthrough struct {
	frames [][]byte
	i      int
}

// NewPassthrough replays frames in order, then returns io.EOF.
func NewPassthrough(frames [][]byte) *Passthrough {
	return &Passthrough{frames: frames}
}

// NextFrame returns the next frame or io.EOF when exhausted.
func (p *Passthrough) NextFrame() ([]byte, error) {
	if p.i >= len(p.frames) {
		return nil, io.EOF
	}
	f := p.frames[p.i]
	p.i++
	return f, nil
}

// SendFrames streams Opus frames on a voice Client on a deadline
// schedule (no drift accumulation); interval <= 0 means 20ms.
func SendFrames(ctx context.Context, c *Client, src FrameSource, interval time.Duration) error {
	if interval <= 0 {
		interval = 20 * time.Millisecond
	}
	next := time.Now()
	for {
		f, err := src.NextFrame()
		if err != nil {
			return err
		}
		if err := c.SendOpus(f); err != nil {
			return err
		}
		next = next.Add(interval)
		if d := time.Until(next); d > 0 {
			t := time.NewTimer(d)
			select {
			case <-ctx.Done():
				t.Stop()
				return ctx.Err()
			case <-t.C:
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
	}
}
