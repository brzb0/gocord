# gocord documentation

Modern Discord library for Go covering most of the Discord HTTP API v10 and the Gateway.

Module: `github.com/brzb0/gocord` — Go 1.24+. Current version: v0.1.0 (see CHANGELOG.md).

## Contents

- [Getting started](getting-started.md) — install, first bot, configuration
- [REST reference](rest.md) — every service, parameters, errors, rate limits
- [Gateway guide](gateway.md) — intents, sharding, events, resume, dispatcher
- [Extras](extras.md) — cache, builders, webhooks, OAuth2, testing
- [Changelog](CHANGELOG.md)

## Features

- REST v10: channels, messages, guilds, members, roles, bans, threads, invites, users,
  webhooks, application commands, interactions, emojis, stickers, audit log, AutoMod,
  scheduled events, voice regions, stage instances.
- Gateway: identify/resume, heartbeats with ACK enforcement, auto-reconnect with backoff,
  auto-sharding via `/gateway/bot`, typed dispatch with `gocord.On[T]`.
- In-memory cache (optional) fed by Gateway events.
- Fluent builders for messages, embeds and slash commands.
- Webhook client (no bot token) and OAuth2 helpers.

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
