# gocord documentation

Modern Discord library for Go covering most of the Discord HTTP API v10 and the Gateway.

Module: `github.com/brzb0/gocord` — Go 1.26+. Current version: v0.3.0 (see CHANGELOG.md).

## Contents

- [Getting started](getting-started.md) — install, first bot, configuration
- [REST reference](rest.md) — every service, parameters, errors, rate limits
- [Gateway guide](gateway.md) — intents, sharding, events, resume, dispatcher
- [Extras](extras.md) — cache, builders, webhooks, OAuth2, testing
- [Voice](voice.md) — voice + video transport, Opus/ffmpeg, E2E encryption
- [Changelog](CHANGELOG.md)

## Features

- REST v10: channels, messages, guilds, members, roles, bans, threads, invites, users,
  webhooks, application commands, interactions, emojis, stickers, audit log, AutoMod,
  scheduled events, voice regions, stage instances.
- Gateway: identify/resume, heartbeats with ACK enforcement, auto-reconnect with backoff,
  60+ typed events, optional async dispatch, voice state/server update wiring.
  auto-sharding via `/gateway/bot`, typed dispatch with `gocord.On[T]`.
- In-memory cache (optional) fed by Gateway events.
- Fluent builders for messages, embeds and slash commands.
- Webhook client (no bot token) and OAuth2 helpers.
- Voice: gateway + encrypted UDP, Opus passthrough, ffmpeg helpers, video RTP,
  application-layer E2E (no DAVE).

## Packages

| Package | Purpose |
|---|---|
| `gocord` | High-level `Client`, options, `On[T]` helper |
| `discord` | Entity types: `ID`, `User`, `Guild`, `Channel`, `Message`, `Embed`, `Interaction` |
| `rest` | HTTP client plus one service per resource (`Messages()`, `Guilds()`, ...) |
| `gateway` | Shard `Conn`/`Manager`, `Dispatcher`, event payloads |
| `cache` | `MemoryCache` fed by Gateway events |
| `builders` | `Message`, `Embed`, `Command`, buttons |
| `webhooks` | Webhook delivery without a bot token |
| `oauth2` | Authorization-code exchange plus Bearer user lookup |

## Out of scope

Voice audio (UDP/Opus) is intentionally not part of v0.1.0. The `voice` package only
covers voice regions and stage instances. See the main README for the runnable examples
under `examples/`.
