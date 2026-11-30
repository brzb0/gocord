# Changelog

## [0.4.0] - 2026-11-30

### Security / correctness hardening (voice + DAVE)
- Voice gateway reads serialized (no concurrent ReadMessage), 4007/4009-aware
- DAVE sessions are per-channel: only same-channel members join the group;
leaving a channel closes its session (rejoin starts fresh via EnableDAVE)
- Stale-dial generation guard, drop() cancels contexts, fatal close aborts
- msgSeg strict allowlist (@original or snowflake, else Discord 404s)
- fileField sanitized; SendOpus/VideoTrack nil guards; prune/bulk limits
- Ogg packets capped at 1 MiB; FU-A reassembly capped with seq validation
- Cache: deep-copied voice members/users; RemoveGuild/RemoveChannel cleanup
- Manager.OnError hook + staged dial errors (no more silent Dial failures);
  docs/voice.md troubleshooting section for dead connections

## [Unreleased]

### Added
- DAVE E2E via godave (bot-to-bot): voice.DAVE session, Protect/Unprotect
audio+video, SSRC mapping, manager wiring (Enable/Disable/DAVE),
Receive-path auto-decrypt, epoch retention, blob sync helpers
- Guild voice_states in cache (Snapshot/Store/Delete/List + GUILD_CREATE
sync + VoiceStateUpdate wiring), so bots see who was already in voice

### Notes
- DAVE interoperability with official Discord clients is NOT claimed:
godave v0.0.0 covers bot-to-bot media crypto; TreeKEM against Discord's
directory is its documented v0.1 path. Requires a real-channel test.

## [0.3.1]

### Fixed
- Test race in voice handshake test (atomic opcode capture, found via -race on WSL)

## [0.3.0] - 2026-11-30

### Added
- Voice: gateway (identify/resume/heartbeat/select-protocol), encrypted UDP
  (xsalsa20_poly1305_suffix), speaking, keepalive, loopback-tested
- Opus passthrough (zero-decode send), ffmpeg helpers (decode/encode), Ogg reader
- Video RTP plumbing (H264/VP8 via pion/rtp, RTCP PLI keyframes)
- Application-layer E2E (XChaCha20 group key + rotation, non-DAVE)
- Per-guild voice manager wired to the gateway (join/leave/state tracking)
- Voice docs, examples hooks, CI already covers the new package

### Fixed
- Voice handshake is synchronous (Dial completes Ready + session description)
- Video RTP is encrypted and demultiplexed by SSRC/PT; FU-A reassembly capped
- Gateway reader goroutine + cancellable reads; missed-ACK and fatal close handling
- Manager reconnect with dialing guard, per-guild cancel, fatal drops pending
- Ogg lacing with packet caps; ffmpeg reaps children on Close; no user argv
- Strict msgSeg (@original/snowflake else "0"); per-route 401 breaker; file upload caps

### Fixed
- Voice handshake reads Ready/session description synchronously (Dial is real)
- Video RTP is encrypted and demultiplexed by SSRC; H264 FU-A reassembly
- Gateway heartbeat on its own ticker; keepalive on its own goroutine
- Manager reconnect support with dialing guard, no auto-reconnect storms
- Ogg lacing for continued packets; ffmpeg children reaped on Close
- Input validation: endpoint host, discovery length, prune/ban/message caps

## [0.2.0] - 2026-11-30

### Added
- Message attachments via multipart (auto-filled attachment refs), emoji/sticker create/edit/delete
- Poll sending (builders.NewPoll) and Message.Poll on receive; components V2 types + helpers
- Monetization: SKUs().List, Entitlements().List/CreateTest/Consume/DeleteTest + ENTITLEMENT_* events
- 30+ gateway events (threads, reactions, invites, polls votes, audit log, integrations, webhooks...)
- Missing endpoints: thread members/archived, channel permissions, followers, group DMs, ban get/bulk, channel positions, invites list, prune, member search, webhook messages, followup edit/delete, stage/scheduled-event get/edit, user modify/get-member
- Dispatcher.SetAsync, 401 circuit breaker, path segment escaping (seg), store-copy cache
- CI workflow (build/vet/test incl. -race), bot example with poll and V2 demo
- Multipart uploads hardened (filename/content-type sanitized, 10 files / 25 MiB caps)
- Poll validation (1..10 answers, emoji support, duration clamp) and @original-safe webhook paths
- 401 breaker scoped per route; 5xx Retry-After honored up to 300s; prune/bulk-ban limits
- Dispatcher.SetAsync race-free; cache deep-copies stored members/roles/users; RemoveChannel cleanup

## [0.1.1] - 2026-11-29

### Fixed
- Rate limiter honors X-RateLimit-Global and X-RateLimit-Scope: global on 429
- Scope recorded on RateLimitedError; X-RateLimit-Reset epoch fallback
- Gateway 4007/4009 reconnect with a fresh session instead of resuming
- Removed Guilds().Delete (no such Discord endpoint)
- Webhook Execute supports thread_id / with_components via ExecuteWith
- 429 global signals honored from headers; scope recorded; Reset epoch fallback
- Gateway 4007/4009 reconnect fresh; Guilds().Delete removed (no such endpoint)
- Clamped bucket resets; headers-only updates; staleSession; conditional webhook body

## [0.1.0] - 2026-11-29

### Fixed
- Gateway sends the raw token in Identify/Resume (Bot prefix is HTTP-only)
- Serialized gateway websocket writes; missed ACKs force a resume
- No reconnect on fatal close codes (4004, 4010-4014)
- Ban: seconds in body (0-7d), reason via X-Audit-Log-Reason
- Followup uses ?wait=true
- oauth2 checks status, rejects empty tokens and inputs
- GUILD_UPDATE merges cached detail; GUILD_DELETE respects unavailable
- SyncGuilds evicts by IDs only, never stores READY skeletons
- doc.go example uses discord.Intent

### Changed
- Rate limiter: RWMutex, time-based eviction, bucketKey collapses IDs, codes, tokens, emojis
- Dispatcher: shared decode per type, panic recovery, onError race fixed, 6 event registrations added
- Cache: per-map locks, User/DeleteMember/DeleteRole/IsUnavailable/UpdateGuild, cleanup on removal
- REST: tuned transport, body drain, token redaction, DoWithHeaders, PathEscape, Retry-After clamped to 300s
- Tests assert real behavior against mocks; cache and dispatcher coverage added
