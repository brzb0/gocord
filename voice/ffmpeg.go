package voice

import (
	"fmt"
	"io"
	"os/exec"
	"sync"
)

// FFmpegPath names the ffmpeg binary. Override it for custom installs.
var FFmpegPath = "ffmpeg"

// procRC reaps the ffmpeg child when closed: it closes stdout,
// kills the process if still running, then waits, so no zombie or
// leaked pipe is left behind.
type procRC struct {
	io.ReadCloser
	cmd  *exec.Cmd
	once sync.Once
	err  error
}

func (p *procRC) Close() error {
	p.once.Do(func() {
		_ = p.ReadCloser.Close()
		if p.cmd.Process != nil {
			_ = p.cmd.Process.Kill()
		}
		p.err = p.cmd.Wait()
	})
	return p.err
}

// ffmpeg runs a conversion with stdin/stdout pipes.
func ffmpeg(args []string, stdin io.Reader) (io.ReadCloser, error) {
	cmd := exec.Command(FFmpegPath, args...)
	if stdin != nil {
		cmd.Stdin = stdin
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("voice/ffmpeg: start: %w (is ffmpeg installed?)", err)
	}
	return &procRC{ReadCloser: out, cmd: cmd}, nil
}

// DecodeToPCM converts any ffmpeg-readable audio into raw PCM s16le
// 48 kHz stereo. The input format is auto-detected; explicit input
// options are intentionally unsupported (no user-controlled argv).
// Close the stream to stop and reap ffmpeg.
func DecodeToPCM(src io.Reader) (io.ReadCloser, error) {
	return ffmpeg([]string{
		"-hide_banner", "-loglevel", "error",
		"-i", "pipe:0",
		"-f", "s16le", "-ar", "48000", "-ac", "2",
		"pipe:1",
	}, src)
}

// EncodeOpus converts raw PCM s16le 48 kHz stereo into an Ogg Opus
// stream suitable for OggReader. Close the stream to stop ffmpeg.
func EncodeOpus(src io.Reader) (io.ReadCloser, error) {
	return ffmpeg([]string{
		"-hide_banner", "-loglevel", "error",
		"-f", "s16le", "-ar", "48000", "-ac", "2",
		"-i", "pipe:0",
		"-c:a", "libopus", "-b:a", "96k", "-frame_duration", "20",
		"-f", "opus", "pipe:1",
	}, src)
}
