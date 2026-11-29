# Getting started

## Requirements

- Go 1.24 or newer.
- A Discord application with a bot token: https://discord.com/developers/applications
- The `DISCORD_TOKEN` environment variable in the examples below.

## Install

```bash
go get github.com/brzb0/gocord
```

Only dependency besides the standard library: `github.com/gorilla/websocket`.

## First bot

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

	// c.Run blocks until ctx ends and reconnects automatically.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := c.Run(ctx); err != nil {
		log.Println("exit:", err)
	}
}
```

## Configuration

```go
c, _ := gocord.New(token,
	gocord.WithIntents(discord.IntentGuilds|discord.IntentGuildMessages),
	gocord.WithShards(0),            // 0 = auto via /gateway/bot
	gocord.WithoutCache(),           // opt out of the memory cache
	gocord.WithApplicationID(appID), // needed for some interaction flows
)
```

## Tokens

`New` accepts the raw token or the `"Bot "`-prefixed form. The prefix is
HTTP-only and is applied inside `rest.Client`; the Gateway always receives
the raw token. For OAuth2 Bearer tokens use `rest.New(token, false)` or the
`oauth2` package directly.

## Privileged intents

`IntentMessageContent`, `IntentGuildMembers` and `IntentGuildPresences` must be
enabled in the Developer Portal and approved where required, otherwise the
Gateway closes the connection with a fatal code (see the Gateway guide).
