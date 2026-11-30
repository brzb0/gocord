package voice

import (
	"context"
	"errors"
	"strconv"

	godave "github.com/brzb0/godave"
	gdcode "github.com/brzb0/godave/pkg/codec"
	gdgroup "github.com/brzb0/godave/pkg/group"
	gdmedia "github.com/brzb0/godave/pkg/media"
	gdsframe "github.com/brzb0/godave/pkg/sframe"
	"sync"
)

// DAVE provides godave-based end-to-end encryption for one voice call.
// It works bot-to-bot (or with any godave peer): group membership is
// tracked locally from voice states, and members that joined through a
// blob exchange can be imported with SyncFromBlob.
//
// Scope and limits (read before relying on this):
//   - Single-writer groups: every member must apply the same membership
//     ops in the same order. Concurrent AddMember/RemoveMember/Rotate on
//     two bots fork the epoch with no merge; designate one writer or
//     re-sync via ExportJoinBlob/SyncFromBlob after each mutation.
//   - No TreeKEM directory: there is no key-package/proposal/commit
//     exchange with official Discord clients (godave's documented v0.1).
//     Do not expect interop outside godave peers.
//   - Out-of-band blobs must come over an authenticated, fresh channel:
//     ImportJoinBlob trusts exporter bytes and any epoch >= local.
//   - No forward secrecy beyond godave's ratchet retention (~10s) and
//     no persistent-key zeroing; heap compromise exposes keys.
type DAVE struct {
	client     *godave.Client
	mu         sync.RWMutex
	ssrcToUser map[uint32]uint64
	ssrcCodec  map[uint32]gdcode.Codec
	videoCodec gdcode.Codec
}

// NewDAVE creates a DAVE session for a voice group (typically the guild
// or channel id) as the given user (typically the bot's user id).
func NewDAVE(groupID string, userID uint64) (*DAVE, error) {
	c, err := godave.New(godave.WithGroupID(groupID), godave.WithUserID(userID))
	if err != nil {
		return nil, err
	}
	if err := c.Join(context.Background()); err != nil {
		return nil, err
	}
	return &DAVE{client: c, ssrcToUser: map[uint32]uint64{}, ssrcCodec: map[uint32]gdcode.Codec{}, videoCodec: gdcode.VP9}, nil
}

// Close leaves the DAVE group.
func (d *DAVE) Close() error { return d.client.Leave() }

// Epoch returns the current group epoch.
func (d *DAVE) Epoch() uint64 { return d.client.Epoch() }

// SetVideoCodec selects the codec assumed for received video
// (senders pick per frame via ProtectVideoWithCodec).
func (d *DAVE) SetVideoCodec(c gdcode.Codec) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.videoCodec = c
}

func (d *DAVE) getVideoCodec() gdcode.Codec {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.videoCodec
}

// HandleSpeaking learns the SSRC -> user mapping from speaking events.
func (d *DAVE) HandleSpeaking(ssrc uint32, userID uint64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ssrcToUser[ssrc] = userID
}

// HandleVoiceState tracks group membership: joined=false removes the user.
// SSRC mappings for a removed user are dropped so a reused SSRC cannot
// be misattributed to them.
func (d *DAVE) HandleVoiceState(userID uint64, joined bool) error {
	if joined {
		_, err := d.client.AddMember(userID)
		return err
	}
	d.mu.Lock()
	for ssrc, u := range d.ssrcToUser {
		if u == userID {
			delete(d.ssrcToUser, ssrc)
		}
	}
	d.mu.Unlock()
	_, err := d.client.RemoveMember(userID)
	return err
}

// Rotate advances the group epoch (call sparingly, ideally during
// silence: godave requires receivers to be on the exact current epoch,
// so in-flight frames from the old epoch stop decrypting immediately.
func (d *DAVE) Rotate() (uint64, error) { return d.client.Rotate() }

// ExportJoinBlob returns an out-of-band blob a peer can import with
// SyncFromBlob. Same-process or pre-shared groups do not need it.
func (d *DAVE) ExportJoinBlob() gdgroup.JoinBlob { return d.client.ExportJoinBlob() }

// SyncFromBlob imports a peer's join blob (out-of-band group sync).
func (d *DAVE) SyncFromBlob(blob gdgroup.JoinBlob) error { return d.client.SyncFromBlob(blob) }

// ProtectAudio encrypts one Opus frame; send the returned bytes as the
// RTP payload (via SendOpus/SendRTP with the audio SSRC/PT).
func (d *DAVE) ProtectAudio(plain []byte) ([]byte, error) {
	f, err := d.client.ProtectVoice(plain)
	if err != nil {
		return nil, err
	}
	return f.Wire, nil
}

// ProtectVideo encrypts one video frame with the given godave codec.
func (d *DAVE) ProtectVideo(plain []byte, cdc gdcode.Codec) ([]byte, error) {
	f, err := d.client.ProtectVideoWithCodec(plain, cdc)
	if err != nil {
		return nil, err
	}
	return f.Wire, nil
}

var errUnknownSender = errors.New("voice/dave: unknown SSRC")

func (d *DAVE) senderOf(ssrc uint32) (uint64, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	u, ok := d.ssrcToUser[ssrc]
	return u, ok
}

func (d *DAVE) unprotect(ssrc uint32, wire []byte, media uint8, cdc gdcode.Codec) ([]byte, error) {
	user, ok := d.senderOf(ssrc)
	if !ok {
		return nil, errUnknownSender
	}
	if gdmedia.IsSilencePacket(wire) {
		return d.client.Unprotect(gdmedia.CipherFrame{
			GroupID: d.client.GroupID(),
			Epoch:   d.client.Epoch(),
			Media:   media,
			Sender:  user,
			Codec:   cdc,
			Wire:    wire,
		})
	}
	parsed, err := gdsframe.Parse(wire)
	if err != nil {
		return nil, err
	}
	return d.client.Unprotect(gdmedia.CipherFrame{
		GroupID: d.client.GroupID(),
		Epoch:   d.client.Epoch(),
		Media:   media,
		Sender:  user,
		Nonce:   parsed.Nonce,
		Codec:   cdc,
		Wire:    wire,
	})
}

// UnprotectAudio decrypts a received audio payload from the given SSRC.
func (d *DAVE) UnprotectAudio(ssrc uint32, wire []byte) ([]byte, error) {
	return d.unprotect(ssrc, wire, gdmedia.MediaVoice, gdcode.Opus)
}

// videoCodecCandidates are tried in order when the per-SSRC codec is
// unknown. The session default goes first; winners are cached per SSRC.
var videoCodecCandidates = []gdcode.Codec{gdcode.VP9, gdcode.H264, gdcode.VP8}

// UnprotectVideo decrypts a received video payload for the given SSRC.
// A nil codec means auto-detect: session default first, then common
// codecs, caching the winner per SSRC.
func (d *DAVE) UnprotectVideo(ssrc uint32, wire []byte, cdc *gdcode.Codec) ([]byte, error) {
	if cdc != nil {
		return d.unprotect(ssrc, wire, gdmedia.MediaVideo, *cdc)
	}
	d.mu.RLock()
	cached, ok := d.ssrcCodec[ssrc]
	def := d.videoCodec
	d.mu.RUnlock()
	if ok {
		return d.unprotect(ssrc, wire, gdmedia.MediaVideo, cached)
	}
	cands := append([]gdcode.Codec{def}, videoCodecCandidates...)
	seen := map[gdcode.Codec]bool{}
	var firstErr error
	for _, cc := range cands {
		if seen[cc] {
			continue
		}
		seen[cc] = true
		out, err := d.unprotect(ssrc, wire, gdmedia.MediaVideo, cc)
		if err == nil {
			d.mu.Lock()
			d.ssrcCodec[ssrc] = cc
			d.mu.Unlock()
			return out, nil
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	return nil, firstErr
}

func ParseSnowflake(id string) (uint64, error) {
	return strconv.ParseUint(id, 10, 64)
}
