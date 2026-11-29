# Gateway guide

`Client.Run(ctx)` connects to the Gateway, identifies the bot and blocks until
the context ends. Reconnects resume the session automatically when possible.

## Intents

Intents select which events Discord sends. They live in the `discord` package:

```go
import "github.com/brzb0/gocord/discord"

discord.IntentGuilds | discord.IntentGuildMessages | discord.IntentMessageContent
```

Privileged intents (`MessageContent`, `GuildMembers`, `GuildPresences`) must be
enabled in the Developer Portal. Requesting a disallowed intent closes the
connection with a fatal code (4014) and `Run` returns instead of retrying.
Other fatal codes: 4004 (bad token), 4010-4013 (shard/version/intent errors).

## Sharding

```go
c, _ := gocord.New(token, gocord.WithShards(0)) // 0 = auto via /gateway/bot
```

Only `gateway.discord.gg` hosts are dialed; any other resume/gateway URL is
dropped and replaced with the default. With more than one shard the manager staggers identifies
(`idx/maxConcurrency*5s`, cancellable) and a fatal shard error cancels the
rest. `Close()` stops every shard.

## Receiving events

```go
gocord.On[gateway.MessageCreate](c, func(ctx context.Context, m *gateway.MessageCreate) error {
	log.Println(m.Author.Username, m.Content)
	return nil
})
gocord.On[gateway.GuildMemberUpdate](c, func(ctx context.Context, e *gateway.GuildMemberUpdate) error {
	// ...
	return nil
})
c.OnError(func(event string, err error) { log.Println("dispatch:", event, err) })
```

Handlers run **synchronously on the read loop**: they must not block, or
heartbeats and reads stall. Decode errors and panics are isolated per handler
and reported to `OnError`; sibling handlers still run.

Registered events: READY, MESSAGE_CREATE/UPDATE/DELETE(+BULK), GUILD_CREATE/
UPDATE/DELETE, GUILD_MEMBER_ADD/REMOVE/UPDATE, GUILD_ROLE_CREATE/UPDATE/DELETE,
GUILD_BAN_ADD/REMOVE, CHANNEL_CREATE/UPDATE/DELETE, THREAD_CREATE,
INTERACTION_CREATE, VOICE_STATE_UPDATE, PRESENCE_UPDATE,
MESSAGE_REACTION_ADD, TYPING_START, AUTO_MODERATION_RULE_CREATE,
GUILD_SCHEDULED_EVENT_CREATE.

Using `On[T]` with an unregistered type panics. Prefer value types:
`On[MessageCreate]`, not `On[*MessageCreate]` (pointer form works but wraps
through reflection).

## Resume and heartbeats

- Heartbeats follow the Hello interval. A missed ACK closes the connection
  and forces a resume.
- Reads carry a deadline (3 heartbeats + margin, minimum 30s) and a 2MB frame
  limit.
- `OpReconnect` and invalid sessions trigger reconnect; a non-resumable
  session clears state and re-identifies from sequence 0.
- Backoff (1s doubling to 30s) is cancellable via context or `Close()`.
