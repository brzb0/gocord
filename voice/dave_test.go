package voice

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/brzb0/gocord/discord"
	gdcode "github.com/brzb0/godave/pkg/codec"
)

func TestDAVEAudioRoundtrip(t *testing.T) {
	alice, err := NewDAVE("g1", 1001)
	if err != nil {
		t.Fatal(err)
	}
	bob, err := NewDAVE("g1", 2002)
	if err != nil {
		t.Fatal(err)
	}
	if err := bob.SyncFromBlob(alice.ExportJoinBlob()); err != nil {
		t.Fatal(err)
	}
	if err := alice.HandleVoiceState(2002, true); err != nil {
		t.Fatal(err)
	}
	if err := bob.SyncFromBlob(alice.ExportJoinBlob()); err != nil {
		t.Fatal(err)
	}
	bob.HandleSpeaking(111, 1001)
	alice.HandleSpeaking(222, 2002)
	wire, err := alice.ProtectAudio([]byte("hello-opus"))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := bob.UnprotectAudio(111, wire)
	if err != nil {
		t.Fatalf("unprotect: %v", err)
	}
	if string(plain) != "hello-opus" {
		t.Fatalf("got %q", plain)
	}
	if _, err := bob.UnprotectAudio(999, wire); err == nil {
		t.Fatal("unknown SSRC accepted")
	}
	if err := alice.HandleVoiceState(2002, false); err != nil {
		t.Fatal(err)
	}
}

func TestDAVEVideoRoundtrip(t *testing.T) {
	alice, err := NewDAVE("g2", 1001)
	if err != nil {
		t.Fatal(err)
	}
	bob, err := NewDAVE("g2", 2002)
	if err != nil {
		t.Fatal(err)
	}
	if err := bob.SyncFromBlob(alice.ExportJoinBlob()); err != nil {
		t.Fatal(err)
	}
	if err := alice.HandleVoiceState(2002, true); err != nil {
		t.Fatal(err)
	}
	if err := bob.SyncFromBlob(alice.ExportJoinBlob()); err != nil {
		t.Fatal(err)
	}
	bob.HandleSpeaking(333, 1001)
	frame := append([]byte{0x65}, bytes.Repeat([]byte{0x42}, 64)...)
	wire, err := alice.ProtectVideo(frame, gdcode.H264)
	if err != nil {
		t.Fatal(err)
	}
	h264 := gdcode.H264
	out, err := bob.UnprotectVideo(333, wire, &h264)
	if err != nil {
		t.Fatalf("unprotect video: %v", err)
	}
	if !bytes.Equal(out, frame) {
		t.Fatal("video mismatch")
	}
}

func TestDAVESilencePassthrough(t *testing.T) {
	alice, err := NewDAVE("g4", 1001)
	if err != nil {
		t.Fatal(err)
	}
	defer alice.Close()
	bob, err := NewDAVE("g4", 2002)
	if err != nil {
		t.Fatal(err)
	}
	defer bob.Close()
	if err := bob.SyncFromBlob(alice.ExportJoinBlob()); err != nil {
		t.Fatal(err)
	}
	bob.HandleSpeaking(11, 1001)
	out, err := bob.UnprotectAudio(11, []byte{0xF8, 0xFF, 0xFE})
	if err != nil {
		t.Fatalf("silence rejected: %v", err)
	}
	if len(out) != 3 || out[0] != 0xF8 {
		t.Fatalf("silence not passed through: %v", out)
	}
}

func TestDAVEChannelScoping(t *testing.T) {
	m := NewManager(nil, nil, nil)
	m.SetUserID("1001")
	if _, err := m.EnableDAVE("9"); err != nil {
		t.Fatal(err)
	}
	mine := discord.ID("10")
	// Self joins channel 10.
	m.HandleStateUpdate("9", "1001", &mine, "sess")
	d, _ := m.DAVE("9")
	if d == nil {
		t.Fatal("no session")
	}
	base := d.Epoch()
	// Peer in another channel must NOT join the DAVE group.
	other := discord.ID("11")
	m.HandleStateUpdate("9", "2002", &other, "sess2")
	e0 := d.Epoch()
	if e0 != base {
		t.Fatalf("cross-channel peer joined the group (epoch %d -> %d)", base, e0)
	}
	// Peer moves into our channel: epoch must advance (joined).
	m.HandleStateUpdate("9", "2002", &mine, "sess2")
	if e1 := d.Epoch(); e1 == base {
		t.Fatal("same-channel peer was not added")
	}
	// Peer leaves voice entirely: epoch must advance again (removed).
	m.HandleStateUpdate("9", "2002", nil, "sess2")
	if e2 := d.Epoch(); e2 == e0 {
		t.Fatal("leaving peer was not removed")
	}
}

func TestDAVEVideoAutoDetect(t *testing.T) {
	alice, err := NewDAVE("g4", 1001)
	if err != nil {
		t.Fatal(err)
	}
	bob, err := NewDAVE("g4", 2002)
	if err != nil {
		t.Fatal(err)
	}
	if err := bob.SyncFromBlob(alice.ExportJoinBlob()); err != nil {
		t.Fatal(err)
	}
	if err := alice.HandleVoiceState(2002, true); err != nil {
		t.Fatal(err)
	}
	if err := bob.SyncFromBlob(alice.ExportJoinBlob()); err != nil {
		t.Fatal(err)
	}
	bob.HandleSpeaking(9, 1001)
	frame := append([]byte{0x65}, bytes.Repeat([]byte{0x11}, 64)...)
	wire, err := alice.ProtectVideo(frame, gdcode.H264)
	if err != nil {
		t.Fatal(err)
	}
	got, err := bob.UnprotectVideo(9, wire, nil)
	if err != nil {
		t.Fatalf("auto-detect H264 failed: %v", err)
	}
	if !bytes.Equal(got, frame) {
		t.Fatal("auto-detect mismatch")
	}
}

func TestDAVEOnErrorOnDialFailure(t *testing.T) {
	done := make(chan string, 1)
	m := NewManager(nil, nil, nil)
	m.OnError(func(_ discord.ID, err error) { done <- err.Error() })
	m.SetUserID("1")
	// Invalid endpoint fails fast inside Dial with a staged error.
	m.HandleServerUpdate("9", "http://bad", "tok")
	ch := discord.ID("7")
	m.HandleStateUpdate("9", "1", &ch, "sess")
	select {
	case msg := <-done:
		if !strings.HasPrefix(msg, "voice dial: bad endpoint") {
			t.Fatalf("staged error expected, got: %s", msg)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("no dial error reported")
	}
}

func TestDAVELeave(t *testing.T) {
	a, err := NewDAVE("g3", 1001)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := a.ProtectAudio([]byte("x")); err == nil {
		t.Fatal("protect after leave should fail")
	}
}
