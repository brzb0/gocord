package voice

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func testKey() Key {
	var k Key
	for i := range k {
		k[i] = byte(i)
	}
	return k
}

func TestCryptoRoundtrip(t *testing.T) {
	k := testKey()
	hdr := make([]byte, 12)
	pkt, err := Seal(nil, hdr, []byte("hello-opus"), &k)
	if err != nil {
		t.Fatal(err)
	}
	if len(pkt) != 12+len("hello-opus")+16+24 {
		t.Fatalf("len %d", len(pkt))
	}
	_, out, err := Open(pkt, &k)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "hello-opus" {
		t.Fatalf("got %q", out)
	}
	pkt[len(pkt)-1] ^= 0xff
	if _, _, err := Open(pkt, &k); err == nil {
		t.Fatal("tampered packet accepted")
	}
}

func TestE2ERoundtrip(t *testing.T) {
	e := NewE2E()
	raw := make([]byte, 32)
	for i := range raw {
		raw[i] = byte(i + 1)
	}
	if err := e.AddKey(7, raw); err != nil {
		t.Fatal(err)
	}
	if err := e.SetActive(7); err != nil {
		t.Fatal(err)
	}
	ct, err := e.Seal([]byte("secret-frame"))
	if err != nil {
		t.Fatal(err)
	}
	if ct[0] != 7 {
		t.Fatal("key id prefix missing")
	}
	pt, err := e.Open(ct)
	if err != nil || string(pt) != "secret-frame" {
		t.Fatalf("open: %v %q", err, pt)
	}
	ct[0] = 9
	if _, err := e.Open(ct); err == nil {
		t.Fatal("unknown key accepted")
	}
}

func TestUDPloopback(t *testing.T) {
	laddr, _ := net.ResolveUDPAddr("udp", "127.0.0.1:0")
	srv, err := net.ListenUDP("udp", laddr)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	k := testKey()
	u, err := DialUDP(srv.LocalAddr().(*net.UDPAddr).IP.String(), srv.LocalAddr().(*net.UDPAddr).Port, 1234, k)
	if err != nil {
		t.Fatal(err)
	}
	defer u.Close()
	frame := bytes.Repeat([]byte{0xab}, 60)
	if err := u.SendOpus(frame); err != nil {
		t.Fatal(err)
	}
	_ = srv.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 2048)
	n, _, err := srv.ReadFromUDP(buf)
	if err != nil {
		t.Fatal(err)
	}
	hdr, payload, err := Open(buf[:n], &k)
	if err != nil {
		t.Fatal(err)
	}
	if len(hdr) != 12 || !bytes.Equal(payload, frame) {
		t.Fatal("roundtrip mismatch")
	}
	if got := binaryBE32(hdr[8:12]); got != 1234 {
		t.Fatalf("ssrc %d", got)
	}
}

func binaryBE32(b []byte) uint32 {
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}

func TestVideoH264Loopback(t *testing.T) {
	laddr, _ := net.ResolveUDPAddr("udp", "127.0.0.1:0")
	srv, err := net.ListenUDP("udp", laddr)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	u, err := DialUDP(srv.LocalAddr().(*net.UDPAddr).IP.String(), srv.LocalAddr().(*net.UDPAddr).Port, 1, testKey())
	if err != nil {
		t.Fatal(err)
	}
	defer u.Close()
	tr := NewVideoTrack(u, 2)
	nal := append([]byte{0x65}, bytes.Repeat([]byte{0x42}, 200)...)
	if err := tr.SendH264(nal, 90000, 0); err != nil {
		t.Fatal(err)
	}
	_ = srv.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 4096)
	n, _, err := srv.ReadFromUDP(buf)
	if err != nil {
		t.Fatal(err)
	}
	vp, err := DepacketizeVideo(buf[:n], VideoPTH264, VideoPTVP8)
	if err != nil {
		t.Fatal(err)
	}
	if vp.Codec != "H264" {
		t.Fatalf("codec %q", vp.Codec)
	}
}

func TestFullDial(t *testing.T) {
	up := websocket.Upgrader{}
	udpAddr, _ := net.ResolveUDPAddr("udp", "127.0.0.1:0")
	udpSrv, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		t.Fatal(err)
	}
	defer udpSrv.Close()
	uport := udpSrv.LocalAddr().(*net.UDPAddr).Port
	var key [32]byte
	for i := range key {
		key[i] = byte(7 + i)
	}
	wsrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		_ = ws.WriteJSON(map[string]interface{}{"op": OpHello, "d": map[string]interface{}{"heartbeat_interval": 45000}})
		var env Envelope
		if err := ws.ReadJSON(&env); err != nil || env.Op != OpIdentify {
			return
		}
		var id Identify
		_ = json.Unmarshal(env.D, &id)
		_ = ws.WriteJSON(map[string]interface{}{"op": OpReady, "d": map[string]interface{}{
			"ssrc": 4242, "ip": "127.0.0.1", "port": uport, "modes": []string{ModeSuffix},
		}})
		if err := ws.ReadJSON(&env); err != nil || env.Op != OpSelectProtocol {
			return
		}
		_ = ws.WriteJSON(map[string]interface{}{"op": OpSessionDesc, "d": map[string]interface{}{
			"mode": ModeSuffix, "secret_key": key[:],
		}})
		select {}
	}))
	defer wsrv.Close()
	go func() {
		buf := make([]byte, 2048)
		for {
			n, addr, err := udpSrv.ReadFromUDP(buf)
			if err != nil {
				return
			}
			if n == 74 {
				resp := make([]byte, 74)
				copy(resp[8:], "127.0.0.1")
				binary.LittleEndian.PutUint16(resp[72:], uint16(uport))
				_, _ = udpSrv.WriteToUDP(resp, addr)
			}
		}
	}()
	wsURL := "ws" + wsrv.URL[len("http"):] + "/"
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	c, err := dialWithURL(ctx, wsURL, VoiceConfig{
		ServerID: "g1", UserID: "u1", SessionID: "s1", Token: "tok",
	}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if c.ssrc != 4242 {
		t.Fatalf("ssrc %d", c.ssrc)
	}
	if err := c.SetSpeaking(true); err != nil {
		t.Fatal(err)
	}
	if err := c.SendOpus(bytes.Repeat([]byte{0x11}, 60)); err != nil {
		t.Fatal(err)
	}
}

func TestAssembleFU(t *testing.T) {
	tr := &VideoTrack{}
	full := append([]byte{0x65}, bytes.Repeat([]byte{0x42}, 300)...)
	frag1 := append([]byte{0x7C, 0x85}, full[1:150]...)
	frag2 := append([]byte{0x7C, 0x45}, full[150:]...)
	if _, ok := tr.AssembleH264(frag1, 10); ok {
		t.Fatal("incomplete frame reported complete")
	}
	out, ok := tr.AssembleH264(frag2, 11)
	if !ok || !bytes.Equal(out, full) {
		t.Fatalf("reassembly failed ok=%v len=%d", ok, len(out))
	}
	if _, ok := tr.AssembleH264(append([]byte{0x7C, 0x04}, full[1:10]...), 99); ok {
		t.Fatal("orphan continuation accepted")
	}
	if _, ok := tr.AssembleH264(append([]byte{0x7C, 0x85}, full[1:30]...), 50); ok {
		t.Fatal("lone start reported complete")
	}
	out2, ok := tr.AssembleH264(append([]byte{0x7C, 0x45}, full[30:60]...), 51)
	if !ok || !bytes.Equal(out2, append([]byte{0x65}, full[1:60]...)) {
		t.Fatal("fresh start after orphan should assemble")
	}
	if _, ok := tr.AssembleH264(append([]byte{0x7C, 0x45}, full[10:20]...), 70); ok {
		t.Fatal("seq gap accepted")
	}
	if !IsH264Keyframe(full) || IsH264Keyframe(frag1) {
		t.Fatal("keyframe detection wrong")
	}
}

func TestVideoDecryptRoundtrip(t *testing.T) {
	laddr, _ := net.ResolveUDPAddr("udp", "127.0.0.1:0")
	srv, err := net.ListenUDP("udp", laddr)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	k := testKey()
	u, err := DialUDP(srv.LocalAddr().(*net.UDPAddr).IP.String(), srv.LocalAddr().(*net.UDPAddr).Port, 7, k)
	if err != nil {
		t.Fatal(err)
	}
	defer u.Close()
	tr := &VideoTrack{udp: u, ssrc: 9}
	nal := append([]byte{0x65}, bytes.Repeat([]byte{0x11}, 3000)...)
	done := make(chan []byte, 16)
	go func() {
		buf := make([]byte, 4096)
		for {
			_ = srv.SetReadDeadline(time.Now().Add(2 * time.Second))
			n, _, err := srv.ReadFromUDP(buf)
			if err != nil {
				return
			}
			cp := append([]byte(nil), buf[:n]...)
			select {
			case done <- cp:
			default:
			}
		}
	}()
	if err := tr.SendH264(nal, 9000, 0); err != nil {
		t.Fatal(err)
	}
	var frags [][]byte
	timeout := time.After(3 * time.Second)
	for len(frags) < 3 {
		select {
		case p := <-done:
			frags = append(frags, p)
		case <-timeout:
			t.Fatalf("only %d fragments", len(frags))
		}
	}
	var asm []byte
	ok := false
	for _, f := range frags {
		seq := uint16(f[2])<<8 | uint16(f[3])
		_, payload, err := Open(f, &k)
		if err != nil {
			t.Fatal(err)
		}
		if out, done2 := tr.AssembleH264(payload, seq); done2 {
			asm, ok = out, true
		}
	}
	if !ok || !bytes.Equal(asm, nal) {
		t.Fatalf("video roundtrip failed ok=%v", ok)
	}
}

func TestGatewayIdentify(t *testing.T) {
	up := websocket.Upgrader{}
	var gotOp atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		_ = ws.WriteJSON(map[string]interface{}{"op": OpHello, "d": map[string]interface{}{"heartbeat_interval": 50}})
		var env Envelope
		if err := ws.ReadJSON(&env); err != nil {
			return
		}
		gotOp.Store(int32(env.Op))
	}))
	defer srv.Close()
	wsURL := "ws" + srv.URL[len("http"):] + "/"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := Connect(ctx, wsURL, "guild1", "user1", "sess1", "tok", false, Callbacks{})
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	if gotOp.Load() != int32(OpIdentify) {
		t.Fatalf("op %d", gotOp.Load())
	}
}
