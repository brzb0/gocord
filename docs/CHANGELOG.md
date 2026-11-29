# Changelog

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
