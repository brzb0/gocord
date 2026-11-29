# gocord

Modern Discord library for Go covering most of the Discord HTTP API v10 and Gateway.

`github.com/brzb0/gocord`

## Features

- **REST (API v10):** channels, messages, guilds, members, roles, bans, threads, invites, users, webhooks, application commands, interactions, emojis, stickers, audit log, AutoMod, scheduled events, voice regions, stage instances.
- **Gateway:** identify/resume, heartbeats, auto-reconnect with backoff, auto-sharding via `/gateway/bot`, typed dispatch with `gocord.On[T]`.
- **Cache:** thread-safe in-memory store (guilds, channels, members, roles) fed by Gateway, optional via `WithoutCache()`.
- **Helpers:** fluent message/embed/command builders, webhook client (no bot token), OAuth2 code exchange.
- **Rate limits:** per-route buckets + global handling with 429 retry.

Out of scope for v1: voice audio (UDP/Opus).

## Install

```bash
go get github.com/brzb0/gocord
```

Requires Go 1.24+.

## Quickstart

```go
package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/brzb0/gocord"
	"github.com/brzb0/gocord/builders"
	"github.com/brzb0/gocord/discord"
	"github.com/brzb0/gocord/gateway"
)

func main() {
	c, err := gocord.New(os.Getenv("DISCORD_TOKEN"),
		gocord.WithIntents(discord.IntentGuilds|discord.IntentGuildMessages|discord.IntentMessageContent),
	)
	if err != nil {
		log.Fatal(err)
	}

	gocord.On[gateway.MessageCreate](c, func(ctx context.Context, m *gateway.MessageCreate) error {
		if m.Author.Bot || m.Content != "!ping" {
			return nil
		}
		_, err := c.Messages().Send(ctx, m.ChannelID,
			builders.NewMessage().Content("pong").Build())
		return err
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := c.Run(ctx); err != nil {
		log.Println("exit:", err)
	}
}
```

See `examples/bot` and `examples/slash`.

## Slash commands

```go
cmd := builders.NewCommand("ping", "Replies with pong").Build()
created, err := c.Interactions().CreateGuildCommand(ctx, appID, guildID, cmd)
```

Respond to an interaction:

```go
gocord.On[gateway.InteractionCreate](c, func(ctx context.Context, in *gateway.InteractionCreate) error {
	i := discord.Interaction(in.Interaction)
	return c.Interactions().Respond(ctx, i.ID, i.Token, discord.InteractionResponse{
		Type: discord.CallbackChannelMessageWithSource,
		Data: &discord.InteractionCallbackData{Content: "hola desde gocord"},
	})
})
```

## Packages

| Package | Purpose |
|---|---|
| `gocord` | High-level `Client`, options, `On[T]` helper |
| `discord` | Entity types: `ID`, `User`, `Guild`, `Channel`, `Message`, `Embed`, `Interaction`, etc. |
| `rest` | HTTP client + services (`Messages()`, `Guilds()`, `Interactions()`, ...) |
| `gateway` | Shard `Conn`/`Manager`, `Dispatcher`, event payloads |
| `cache` | `MemoryCache` fed by Gateway |
| `builders` | `Message`, `Embed`, `Command`, buttons |
| `webhooks` | Webhook execute without a bot token |
| `oauth2` | Code exchange + Bearer user lookup |

## REST examples

```go
msg, _ := c.Messages().Send(ctx, channelID, rest.SendParams{Content: "hi"})
msgs, _ := c.Messages().History(ctx, channelID, rest.HistoryQuery{Limit: 20})
member, _ := c.Members().Get(ctx, guildID, userID)
_ = c.Members().AddRole(ctx, guildID, userID, roleID)
```

Errors are typed:

```go
var apiErr *rest.APIError
if errors.As(err, &apiErr) {
	log.Println(apiErr.Code, apiErr.Message)
}
```

## Gateway events

```go
gocord.On[gateway.GuildCreate](c, func(ctx context.Context, g *gateway.GuildCreate) error { ... })
gocord.On[gateway.MessageReactionAdd](c, func(ctx context.Context, e *gateway.MessageReactionAdd) error { ... })
c.OnError(func(event string, err error) { log.Println(event, err) })
```

With `WithoutCache()` the client keeps no state; otherwise `c.Cache()` exposes guilds/channels/members/roles.

## Configuration

```go
c, _ := gocord.New(token,
	gocord.WithIntents(discord.IntentGuilds|discord.IntentGuildMessages),
	gocord.WithShards(2),            // 0 = auto
	gocord.WithoutCache(),           // opt-out of cache
	gocord.WithApplicationID(appID),
)
```

Auth: `New` accepts a raw token or `"Bot ..."`; `rest.New(token, bot)` also supports Bearer tokens for OAuth2.

## Testing

```bash
go build ./...
go vet ./...
go test ./... -count=1
```
