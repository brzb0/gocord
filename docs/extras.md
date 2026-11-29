# Extras: cache, builders, webhooks, OAuth2, testing

## Cache — `cache.MemoryCache`

Enabled by default; disable with `gocord.WithoutCache()`.

```go
c.Cache().Guild(guildID)            // (*discord.Guild, bool)
c.Cache().Channel(channelID)        // (*discord.Channel, bool)
c.Cache().Member(guildID, userID)   // (*discord.Member, bool)
c.Cache().Role(guildID, roleID)     // (*discord.Role, bool)
c.Cache().User(userID)              // (*discord.User, bool)
c.Cache().Guilds()                  // []*discord.Guild
c.Cache().IsUnavailable(guildID)    // transient outage marker
```

The cache is fed by Gateway events (guilds, channels, threads, members, roles,
`LastMessageID`). `READY` evicts guilds that are gone. `GUILD_DELETE` with
`unavailable=true` only marks the guild instead of evicting it.

Returned pointers are shared snapshots and **must not be mutated**.

## Builders — `builders`

```go
msg := builders.NewMessage().
	Content("hello").
	AddEmbed(builders.NewEmbed().Title("t").Description("d").Color(0x5865F2).Build()).
	AddComponentRow(builders.Button(discord.ButtonPrimary, "ok", "ok-btn")).
	Ephemeral().
	Build() // rest.SendParams

cmd := builders.NewCommand("ping", "Replies with pong").
	Option(builders.StringOption("msg", "message", false)).
	NoDM().
	Build() // discord.ApplicationCommand
```

Helpers: `LinkButton(label, url)`, `IntOption`, `UserOption`, embed
`Footer/Author/Field/Image/Thumbnail`.

## Webhooks — `webhooks`

Token-based delivery without a bot token. The token never appears in errors.

```go
w := webhooks.New(webhookID, webhookToken)
msg, err := w.Execute(ctx, discord.FollowupMessage{Content: "deployed"}, "bot", "")
```

## OAuth2 — `oauth2`

```go
tok, err := oauth2.Exchange(ctx, clientID, clientSecret, code, redirectURI)
user, err := oauth2.User(ctx, tok.AccessToken)
```

Both calls reject empty inputs locally and return typed errors for
Discord error payloads (`invalid_grant`, ...).

## Polls and components V2

```go
poll := builders.NewPoll("Best language?").Answer("Go").Answer("Rust").DurationHours(24).BuildPtr()
_, _ = c.Messages().Send(ctx, channelID, builders.NewMessage().Content("vote").Build())
// V2 layout (needs ComponentsV2Flag)
row := builders.Container(nil, builders.TextDisplay("# Title"), builders.Separator(true, 1))
```

Ask for `AUTO_MODERATION_*` and poll intents when using those events.

## Resilience

- Repeated 401s trip a 5-minute circuit breaker (`rest.AuthError`) instead
  of hammering Discord toward a Cloudflare ban.
- `Dispatcher.SetAsync(workers, queue)` moves delivery off the read loop
  (ordering is lost; full queues drop with an `OnError` report).

## Polls in messages

```go
poll := builders.NewPoll("Best language?").Answer("Go").AnswerWithEmoji("Rust", "\U0001F980").DurationHours(24)
_, _ = c.Messages().Send(ctx, channelID, builders.NewMessage().Content("vote").Build())
// attach with rest.SendParams{Poll: poll.BuildPtr(), Files: ...}
```

Polls need 1..10 answers and a question; duration clamps to 1..768h.
Invalid polls fail at marshal time with `*discord.PollError`.

## Testing

```bash
go build ./...
go vet ./...
go test ./... -count=1
```

REST tests run against `httptest` mocks by pointing the client base URL at
the mock server. `go test -race` needs a working race toolchain; it does not
link on some Windows setups (standard library issue, unrelated to this code).

## Versioning

Releases use tags (`v0.1.0`, ...) and are described in CHANGELOG.md.
Voice audio (UDP/Opus) is out of scope for the 0.x line.
