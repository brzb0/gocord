# Voice guide

The `voice` package implements Discord voice: gateway handshake, encrypted UDP
transport, Opus audio send/receive, encrypted video RTP plumbing and
optional application-layer end-to-end encryption. No CGO is required; video encoding
and Opus encode/decode helpers are pluggable.

Signal flow: your bot joins via the main gateway (`Client.VoiceManager().Join`),
Discord replies with `VOICE_STATE_UPDATE` (session id) and
`VOICE_SERVER_UPDATE` (endpoint + token), the voice manager dials the voice
gateway, negotiates UDP (`xsalsa20_poly1305_suffix`) and streams RTP.

## Joining a channel

```go
vm := c.VoiceManager()
_ = vm.Join(guildID, channelID) // needs VOICE state intent
conn, ok := vm.Conn(guildID)    // ready once handshake + UDP complete
_ = vm.Leave(guildID)
```

Voice connections need the `GUILD_VOICE_STATES` intent. The manager keeps one
`voice.Client` per guild and drops it on leave/kick (nil channel update).

There is no auto-reconnect: a dropped connection stays down (pending
server state is retained). Call `VoiceManager().Reconnect(guildID)` to
re-dial, e.g. from your error handler. `Leave` clears pending state.

## Sending audio

Audio is raw Opus frames, 20 ms each (48 kHz). Two paths:

```go
// 1. Pre-encoded Opus (zero decode cost): packets from an .ogg file.
frames, _ := voice.OggFrames(fileOrFFmpegPipe, 0)
src := voice.NewPassthrough(frames)
_ = voice.SendFrames(ctx, conn, src, 20*time.Millisecond)

// 2. Single frame at a time (capture, TTS, effects pipelines).
_ = conn.SetSpeaking(true)
_ = conn.SendOpus(frame) // auto sequence + timestamp (+960 per frame)
_ = conn.SetSpeaking(false)
```

`SendFrames` ticks every 20 ms; pacing stays with the caller. `SetSpeaking`
drives the speaking indicator other clients see.

## Receiving audio

```go
vm := voice.NewManager(sendOp,
    func(p voice.Packet) {
        // p.Payload is heap-allocated per packet: safe to retain,
        // and worth pooling or reusing if you process at scale.
        _ = p.Payload
    },
    func(guildID discord.ID, s voice.Speaking) {},
)
```

Receive buffers come from a `sync.Pool` (no per-packet allocation).
Decrypt failures are skipped silently; only fatal transport errors end `Run`.
RTCP packets on the socket are ignored.

## Opus encode/decode without CGO

The core never decodes: it moves opaque Opus frames. For anything else,
use the `ffmpeg` helper (external binary, no build dependency):

```go
pcm, _ := voice.DecodeToPCM(mp3File)      // PCM s16le 48kHz stereo
ogg, _ := voice.EncodeOpus(pcmStream)      // Ogg Opus, feed OggFrames
frames, _ := voice.OggReader(ogg).NextPacket()
```

Set `voice.FFmpegPath` for custom installs. Skip the helper when a
stream is already Opus — passthrough has zero CPU cost.

## End-to-end encryption (non-DAVE)

`voice.E2E` wraps payloads in `keyID(1) + nonce(24) + XChaCha20-Poly1305`
*inside* the Discord transport encryption. The server only ever sees
ciphertext it cannot open; decryption needs the group key, distributed
out of band (DM, dashboard, QR). Rotate with `AddKey` + `SetActive`.

Standard Discord clients cannot decode E2E streams (documented). This is
bot-to-bot / bot-to-custom-client encryption, not MLS/DAVE interoperable.

```go
e2e := voice.NewE2E()
_ = e2e.AddKey(1, groupKey32) // 32 bytes, shared out of band
_ = e2e.SetActive(1)
ct, _ := e2e.Seal(opusFrame) // send ct as the "frame"
pt, _ := e2e.Open(ct)        // on receive, before playback
```

## Video

`voice.NewVideoTrack(udpConn, ssrc)` sends/receives RTP video on the same
UDP transport (use `ssrc+1` next to audio). Packetization uses `pion/rtp`
(pure Go): H.264 NAL units and VP8 frames, marker bit on the last packet
of each frame. Keyframes can be requested with `RequestKeyframe` (RTCP PLI).
Encoding/decoding stays with you (ffmpeg or hardware); the library moves
and orders packets and parses `DepacketizeVideo` results (`H264`/`VP8`).

```go
track := voice.NewVideoTrack(udp, audioSSRC+1)
_ = track.SendH264(nalu, rtpTimestamp, 0) // 0 = default payload type
vp, _ := voice.DepacketizeVideo(raw, 101, 102)
_ = track.RequestKeyframe(vp.SSRC)
```

## Performance contract (honest version)

What is actually zero-alloc on the hot path: no reflection anywhere,
no per-packet map lookups or manager locks in `route`, pooled 2KB UDP
read buffers (recycled on every outcome, including drops and RTCP).

What allocates per packet (inherent to the design, GC-trivial at
50 pps audio): a 12-byte RTP header, one `secretbox` output buffer per
decrypt (payloads are heap-owned and safe to retain), nonces from
`crypto/rand`, one `Packet` struct + timestamp, and an AEAD instance
per E2E frame. Video multiplies this per fragment (payloader copies +
per-fragment seal), plus `pion/rtp` marshal/unmarshal copies.

Rules of thumb: keep handlers short (decode/re-encode off the read loop
or behind `SetAsync`-style workers), bound the video queue depth
(memory = depth x event size), and prefer passthrough over ffmpeg over
CGO. Profile before optimizing; the nonce RNG and syscalls dominate
any Go-level micro-alloc here.

- Zero allocations on the steady-state hot path: pooled read buffers,
  prebuilt RTP headers, no reflection in the UDP loop.
- One UDP read loop per connection + one ticker for keepalive.
- `Dispatcher.SetAsync` is available if voice-adjacent Gateway handlers
  become the bottleneck; voice callbacks run on the UDP loop — keep them
  short or hand packets to your own pipeline.
- Watch `SendFrames` pacing: drift accumulates if the ticker starves;
  prefer a dedicated goroutine per speaking stream.

## Limits (v0.3.0)

- Encryption: `xsalsa20_poly1305_suffix` only (the Discord default).
- No DAVE/MLS: E2EE voice channels return a clear error path is *not*
  implemented — joining one will fail at mode negotiation; detect it via
  the `modes` list and skip or leave.
- No built-in Opus encode/decode (by design, no CGO): ffmpeg or passthrough.
- Receive-side jitter buffer is minimal (deadline-based read); production
  music bots should add their own buffering for smooth playback.
```
