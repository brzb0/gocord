# REST reference

All services hang off `Client.REST()` or the shortcuts on `gocord.Client`
(`c.Messages()`, `c.Guilds()`, ...). Every call takes a `context.Context`
first and returns decoded Discord types from the `discord` package.

```go
msg, err := c.Messages().Send(ctx, channelID, rest.SendParams{Content: "hi"})
member, err := c.Members().Get(ctx, guildID, userID)
```

## Client

- `rest.New(token, bot)` — `bot=true` adds the `"Bot "` prefix.
- `rest.NewWithHTTP(token, bot, hc)` — custom `*http.Client`. A zero `Timeout`
is replaced with 30s. TLS verification must stay enabled.
- `Do(ctx, method, path, body, out)` — low-level JSON call.
- `DoWithHeaders(ctx, method, path, body, out, headers)` — same plus headers
(for example `X-Audit-Log-Reason`). Never override `Authorization` here.

## Errors

```go
var apiErr *rest.APIError
if errors.As(err, &apiErr) {
	log.Println(apiErr.Code, apiErr.Message, apiErr.Status)
}
var rlErr *rest.RateLimitedError
if errors.As(err, &rlErr) {
	log.Println(rlErr.RetryAfter, rlErr.Global)
}
```

- `APIError{Status, Code, Message}` for Discord error payloads.
- `RateLimitedError{RetryAfter, Global}` when retries are exhausted.
- Webhook and interaction tokens are redacted from error strings.

## Rate limits

Per-route buckets plus the global limit are tracked internally. The client
sleeps until reset and retries 429s (clamped to 300s) and 502/503/504.
IDs in paths must be numeric snowflakes (or `@me`); codes and tokens are
URL-escaped by the library. Global limits are honored from the body flag, the `X-RateLimit-Global` header
or `X-RateLimit-Scope: global`. The scope is recorded on `RateLimitedError`.
When `Reset-After` is absent the absolute `X-RateLimit-Reset` epoch is used.
Note invalid requests (401/403/429) count toward Cloudflare bans, so the
client never retries 401/403 and bounds 429 retries.

Buckets are keyed by collapsed routes: numeric IDs become `:id`, invite codes
`:code`, webhook/interaction tokens `:token`, reaction emojis `:emoji`.

## Messages — `c.Messages()`

```go
// Send
msg, _ := c.Messages().Send(ctx, channelID, rest.SendParams{
	Content: "hello",
	Embeds:  []discord.Embed{e},
	Flags:   64, // ephemeral-style suppress when allowed
})
// Reply
msg, _ := c.Messages().Send(ctx, channelID,
	builders.NewMessage().Content("hi").ReplyTo(channelID, parentID).Build())
// History (limit clamped 1..100)
msgs, _ := c.Messages().History(ctx, channelID, rest.HistoryQuery{Before: lastID, Limit: 50})
// Edit / delete / bulk delete (2-100 messages)
msg, _ := c.Messages().Edit(ctx, channelID, msgID, rest.EditParams{Content: ptr("new")})
_ = c.Messages().Delete(ctx, channelID, msgID)
_ = c.Messages().BulkDelete(ctx, channelID, ids)
// Pins, reactions, crosspost
_ = c.Messages().Pin(ctx, channelID, msgID)
_ = c.Messages().React(ctx, channelID, msgID, "👍")
msg, _ = c.Messages().Crosspost(ctx, channelID, msgID) // announcement channels
```

`SendParams` also supports `TTS`, `AllowedMentions`, `Components`,
`Poll` and `Files`. Files are sent as multipart (`payload_json` +
`files[n]`, with `attachments` auto-filled from file names):

```go
msg, _ := c.Messages().Send(ctx, channelID, rest.SendParams{
	Content: "log",
	Files:   []rest.File{{Name: "log.txt", ContentType: "text/plain", Data: data}},
})
```

`EditParams` uses pointer fields so empty and absent stay distinct.

## Channels — `c.Channels()`

```go
ch, _ := c.Channels().Get(ctx, channelID)
ch, _ = c.Channels().CreateGuildChannel(ctx, guildID, rest.ChannelCreate{Name: "lobby"})
dm, _ := c.Channels().CreateDM(ctx, userID)
ch, _ = c.Channels().Edit(ctx, channelID, rest.ChannelEdit{Topic: ptr("new topic")})
_ = c.Channels().Delete(ctx, channelID)
pins, _ := c.Channels().Pins(ctx, channelID)
_ = c.Channels().Typing(ctx, channelID) // typing indicator, 10s
```

## Guilds, members, roles — `c.Guilds()` / `c.Members()` / `c.Roles()`

```go
g, _ := c.Guilds().Get(ctx, guildID)
chs, _ := c.Guilds().Channels(ctx, guildID)
bans, _ := c.Guilds().Bans(ctx, guildID)
// deleteDays 0..7; reason goes to the X-Audit-Log-Reason header (max 512)
_ = c.Guilds().Ban(ctx, guildID, userID, "spam", 3)
_ = c.Guilds().Unban(ctx, guildID, userID)

m, _ := c.Members().Get(ctx, guildID, userID)
ms, _ := c.Members().List(ctx, guildID, 100, afterID) // limit clamped 1..1000
_ = c.Members().AddRole(ctx, guildID, userID, roleID)
_ = c.Members().RemoveRole(ctx, guildID, userID, roleID)
_ = c.Members().Remove(ctx, guildID, userID) // kick

roles, _ := c.Roles().List(ctx, guildID)
r, _ := c.Roles().Create(ctx, guildID, rest.RoleParams{Name: "mod"})
r, _ = c.Roles().Edit(ctx, guildID, r.ID, rest.RoleParams{Color: ptr(0xFF0000)})
_ = c.Roles().Delete(ctx, guildID, r.ID)
```

## Threads and invites — `c.Threads()` / `c.Invites()`

```go
th, _ := c.Threads().Start(ctx, channelID, "topic", discord.ChannelTypePublicThread, 60)
th, _ = c.Threads().StartFromMessage(ctx, channelID, messageID, "topic", 60)
_ = c.Threads().Join(ctx, threadID)
_ = c.Threads().Leave(ctx, threadID)
active, _ := c.Threads().Active(ctx, guildID) // ActiveThreads{Threads, Members}

inv, _ := c.Invites().Create(ctx, channelID, rest.InviteCreate{MaxAge: 3600})
inv, _ = c.Invites().Get(ctx, "abc123", true) // withCounts
_ = c.Invites().Delete(ctx, "abc123")
```

## Users — `c.Users()`

```go
me, _ := c.Users().Me(ctx)
u, _ := c.Users().Get(ctx, userID)
guilds, _ := c.Users().Guilds(ctx, 100)
conns, _ := c.Users().Connections(ctx) // linked accounts, needs oauth2 scope
```

## Monetization — `c.SKUs()` / `c.Entitlements()`

```go
skus, _ := c.SKUs().List(ctx, appID)
ents, _ := c.Entitlements().List(ctx, appID, rest.EntitlementQuery{UserID: userID})
t, _ := c.Entitlements().CreateTest(ctx, appID, skuID, userID, 2) // 1=guild, 2=user
_ = c.Entitlements().Consume(ctx, appID, t.ID)
_ = c.Entitlements().DeleteTest(ctx, appID, t.ID)
```

Events `ENTITLEMENT_CREATE/UPDATE/DELETE` arrive on the Gateway.

## Interactions — `c.Interactions()`

```go
cmd, _ := c.Interactions().CreateGuildCommand(ctx, appID, guildID,
	builders.NewCommand("ping", "Replies with pong").Build())
cmds, _ := c.Interactions().GuildCommands(ctx, appID, guildID)
cmds, _ = c.Interactions().GlobalCommands(ctx, appID)
// Answer a slash command / button / modal (must respond within 3s)
_ = c.Interactions().Respond(ctx, in.ID, in.Token, discord.InteractionResponse{
	Type: discord.CallbackChannelMessageWithSource,
	Data: &discord.InteractionCallbackData{Content: "hi"},
})
// Followups use ?wait=true and return the message
msg, _ := c.Interactions().Followup(ctx, appID, in.Token,
	discord.FollowupMessage{Content: "done"})
msg, _ = c.Interactions().EditOriginal(ctx, appID, in.Token,
	discord.FollowupMessage{Content: "edited"})
```

## Webhooks, emojis, stickers — `c.Webhooks()` / `c.Emojis()` / `c.Stickers()`

```go
wh, _ := c.Webhooks().Create(ctx, channelID, "deploy-notifier")
whs, _ := c.Webhooks().ChannelWebhooks(ctx, channelID)
whs, _ = c.Webhooks().GuildWebhooks(ctx, guildID)
_ = c.Webhooks().Delete(ctx, wh.ID)

emojis, _ := c.Emojis().List(ctx, guildID)
_ = c.Emojis().Delete(ctx, guildID, emojiID)
st, _ := c.Stickers().Get(ctx, stickerID)
sts, _ := c.Stickers().GuildList(ctx, guildID)
```

Token-based delivery without a bot token lives in the `webhooks` package
(see Extras).

## Moderation and events

```go
// Audit log
log, _ := c.AuditLog().Get(ctx, guildID)
// AutoMod
rules, _ := c.AutoMod().List(ctx, guildID)
rule, _ := c.AutoMod().Create(ctx, guildID, discord.AutoModRule{...})
_ = c.AutoMod().Delete(ctx, guildID, ruleID)
// Scheduled events
evs, _ := c.Events().List(ctx, guildID)
ev, _ := c.Events().Create(ctx, guildID, discord.ScheduledEvent{...})
_ = c.Events().Delete(ctx, guildID, ev.ID)
// Voice regions and stage instances
regions, _ := c.Voice().Regions(ctx)
st, _ := c.Voice().StageInstances(ctx, channelID, "talk")
_ = c.Voice().DeleteStage(ctx, channelID)
// Application
app, _ := c.Applications().Current(ctx)
info, _ := c.Applications().GatewayBot(ctx) // url, shards, session limits
```
```
```
