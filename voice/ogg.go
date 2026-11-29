package voice

import (
	"fmt"
	"io"
)

// OggReader extracts Opus packets from an Ogg container (files or an
// ffmpeg EncodeOpus pipe). The first two packets are the Opus headers
// and are skipped automatically.
type OggReader struct {
	r        io.Reader
	buf      []byte
	segments []byte
	count    int
}

// NewOggReader wraps an Ogg Opus byte stream.
func NewOggReader(r io.Reader) *OggReader {
	return &OggReader{r: r}
}

func (o *OggReader) fill(n int) error {
	idle := 0
	for len(o.buf) < n { // bounded by callers (headers+segments <= ~300B)
		tmp := make([]byte, 4096)
		m, err := o.r.Read(tmp)
		if m == 0 && err == nil {
			idle++
			if idle > 1000 {
				return fmt.Errorf("voice/ogg: reader stalled")
			}
			continue
		}
		idle = 0
		if m > 0 {
			o.buf = append(o.buf, tmp[:m]...)
		}
		if err != nil {
			if err == io.EOF && len(o.buf) >= n {
				return nil
			}
			return err
		}
	}
	return nil
}

// NextPacket returns the next complete audio packet, reassembling
// laced (continued) packets. The two Opus header packets are skipped.
func (o *OggReader) NextPacket() ([]byte, error) {
	for {
		var pkt []byte
		for {
			if len(o.segments) == 0 {
				if err := o.nextPage(); err != nil {
					return nil, err
				}
			}
			sz := int(o.segments[0])
			o.segments = o.segments[1:]
			if err := o.fill(sz); err != nil {
				return nil, err
			}
			if len(pkt)+sz > 1<<20 {
				return nil, fmt.Errorf("voice/ogg: packet too large")
			}
			pkt = append(pkt, o.buf[:sz]...)
			o.buf = o.buf[sz:]
			if sz < 255 {
				break
			}
		}
		o.count++
		if o.count <= 2 {
			continue
		}
		return pkt, nil
	}
}

// nextPage consumes one Ogg page header, queuing its segment table.
func (o *OggReader) nextPage() error {
	if err := o.fill(27); err != nil {
		return err
	}
	if string(o.buf[:4]) != "OggS" {
		return fmt.Errorf("voice/ogg: bad capture pattern")
	}
	nseg := int(o.buf[26])
	if err := o.fill(27 + nseg); err != nil {
		return err
	}
	segs := o.buf[27 : 27+nseg]
	o.buf = o.buf[27+nseg:]
	o.segments = append(o.segments, segs...)
	return nil
}

// OggFrames drains up to max audio packets (0 = all).
func OggFrames(r io.Reader, max int) ([][]byte, error) {
	or := NewOggReader(r)
	var out [][]byte
	for max <= 0 || len(out) < max {
		p, err := or.NextPacket()
		if err == io.EOF {
			break
		}
		if err != nil {
			return out, err
		}
		out = append(out, p)
	}
	return out, nil
}
