package rest

import (
	"context"
	"net/http"

	"github.com/brzb0/gocord/discord"
)

// EmojiService covers custom emojis.
type EmojiService struct{ c *Client }

func (c *Client) Emojis() *EmojiService { return &EmojiService{c} }

func (s *EmojiService) List(ctx context.Context, guildID discord.ID) ([]discord.Emoji, error) {
	return GetSlice[discord.Emoji](ctx, s.c, "/guilds/"+string(guildID)+"/emojis")
}

func (s *EmojiService) Get(ctx context.Context, guildID, emojiID discord.ID) (*discord.Emoji, error) {
	return Get[discord.Emoji](ctx, s.c, "/guilds/"+string(guildID)+"/emojis/"+string(emojiID))
}

func (s *EmojiService) Delete(ctx context.Context, guildID, emojiID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/guilds/"+string(guildID)+"/emojis/"+string(emojiID), nil, nil)
}

// StickerService covers stickers.
type StickerService struct{ c *Client }

func (c *Client) Stickers() *StickerService { return &StickerService{c} }

func (s *StickerService) Get(ctx context.Context, id discord.ID) (*discord.Sticker, error) {
	return Get[discord.Sticker](ctx, s.c, "/stickers/"+string(id))
}

func (s *StickerService) GuildList(ctx context.Context, guildID discord.ID) ([]discord.Sticker, error) {
	return GetSlice[discord.Sticker](ctx, s.c, "/guilds/"+string(guildID)+"/stickers")
}

// AuditLogService.
type AuditLogService struct{ c *Client }

func (c *Client) AuditLog() *AuditLogService { return &AuditLogService{c} }

func (s *AuditLogService) Get(ctx context.Context, guildID discord.ID) (*discord.AuditLog, error) {
	return Get[discord.AuditLog](ctx, s.c, "/guilds/"+string(guildID)+"/audit-logs")
}

// AutoModService covers Auto Moderation rules.
type AutoModService struct{ c *Client }

func (c *Client) AutoMod() *AutoModService { return &AutoModService{c} }

func (s *AutoModService) List(ctx context.Context, guildID discord.ID) ([]discord.AutoModRule, error) {
	return GetSlice[discord.AutoModRule](ctx, s.c, "/guilds/"+string(guildID)+"/auto-moderation/rules")
}

func (s *AutoModService) Create(ctx context.Context, guildID discord.ID, r discord.AutoModRule) (*discord.AutoModRule, error) {
	return Post[discord.AutoModRule](ctx, s.c, "/guilds/"+string(guildID)+"/auto-moderation/rules", r)
}

func (s *AutoModService) Delete(ctx context.Context, guildID, ruleID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/guilds/"+string(guildID)+"/auto-moderation/rules/"+string(ruleID), nil, nil)
}

// ScheduledEventService covers guild scheduled events.
type ScheduledEventService struct{ c *Client }

func (c *Client) ScheduledEvents() *ScheduledEventService { return &ScheduledEventService{c} }

func (s *ScheduledEventService) List(ctx context.Context, guildID discord.ID) ([]discord.ScheduledEvent, error) {
	return GetSlice[discord.ScheduledEvent](ctx, s.c, "/guilds/"+string(guildID)+"/scheduled-events")
}

func (s *ScheduledEventService) Create(ctx context.Context, guildID discord.ID, e discord.ScheduledEvent) (*discord.ScheduledEvent, error) {
	return Post[discord.ScheduledEvent](ctx, s.c, "/guilds/"+string(guildID)+"/scheduled-events", e)
}

func (s *ScheduledEventService) Delete(ctx context.Context, guildID, eventID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/guilds/"+string(guildID)+"/scheduled-events/"+string(eventID), nil, nil)
}

// VoiceService covers voice regions + stage instances.
type VoiceService struct{ c *Client }

func (c *Client) Voice() *VoiceService { return &VoiceService{c} }

func (s *VoiceService) Regions(ctx context.Context) ([]discord.VoiceRegion, error) {
	return GetSlice[discord.VoiceRegion](ctx, s.c, "/voice/regions")
}

func (s *VoiceService) StageInstances(ctx context.Context, channelID discord.ID, topic string) (*discord.StageInstance, error) {
	return Post[discord.StageInstance](ctx, s.c, "/stage-instances", map[string]interface{}{"channel_id": channelID, "topic": topic})
}

func (s *VoiceService) DeleteStage(ctx context.Context, channelID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/stage-instances/"+string(channelID), nil, nil)
}

// ApplicationService covers the bot application.
type ApplicationService struct{ c *Client }

func (c *Client) Applications() *ApplicationService { return &ApplicationService{c} }

func (s *ApplicationService) Current(ctx context.Context) (*discord.Application, error) {
	return Get[discord.Application](ctx, s.c, "/applications/@me")
}

type GatewayBotInfo struct {
	URL               string `json:"url"`
	Shards            int    `json:"shards"`
	SessionStartLimit struct {
		Total          int `json:"total"`
		Remaining      int `json:"remaining"`
		ResetAfter     int `json:"reset_after"`
		MaxConcurrency int `json:"max_concurrency"`
	} `json:"session_start_limit"`
}

func (s *ApplicationService) GatewayBot(ctx context.Context) (GatewayBotInfo, error) {
	var out GatewayBotInfo
	err := s.c.Do(ctx, http.MethodGet, "/gateway/bot", nil, &out)
	return out, err
}
