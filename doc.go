// Package gocord is a modern Discord library for Go.
//
// It covers the Discord HTTP API v10 (channels, messages, guilds, roles,
// threads, invites, webhooks, audit log, automod, scheduled events, emojis,
// stickers, voice regions, stage instances, application commands and
// interaction responses), the Gateway with sharding/resume, an in-memory
// cache and helpers for embeds, messages and slash commands.
//
// Basic usage:
//
//	c, _ := gocord.New("Bot TOKEN", gocord.WithIntents(gateway.IntentGuilds|gateway.IntentGuildMessages))
//	gocord.On[gateway.MessageCreate](c, func(ctx context.Context, m *gateway.MessageCreate) error {
//		return c.Messages().Send(ctx, m.ChannelID, rest.SendParams{Content: "hola"})
//	})
//	_ = c.Run(context.Background())
//
// Voice audio (UDP/Opus) is intentionally out of scope for v1.
package gocord
