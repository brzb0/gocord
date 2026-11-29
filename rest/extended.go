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
	return GetSlice[discord.Emoji](ctx, s.c, "/guilds/"+seg(string(guildID))+"/emojis")
}

// Create uploads a custom emoji. image must be a data URI
// (data:image/png;base64,...), max 256KB before encoding.
func (s *EmojiService) Create(ctx context.Context, guildID discord.ID, name, image string, roles []discord.ID) (*discord.Emoji, error) {
	return Post[discord.Emoji](ctx, s.c, "/guilds/"+seg(string(guildID))+"/emojis", map[string]interface{}{
		"name":  name,
		"image": image,
		"roles": roles,
	})
}

type EmojiEdit struct {
	Name  string       `json:"name,omitempty"`
	Roles []discord.ID `json:"roles,omitempty"`
}

func (s *EmojiService) Edit(ctx context.Context, guildID, emojiID discord.ID, p EmojiEdit) (*discord.Emoji, error) {
	var out discord.Emoji
	if err := s.c.Do(ctx, http.MethodPatch, "/guilds/"+seg(string(guildID))+"/emojis/"+seg(string(emojiID)), p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *EmojiService) Get(ctx context.Context, guildID, emojiID discord.ID) (*discord.Emoji, error) {
	return Get[discord.Emoji](ctx, s.c, "/guilds/"+seg(string(guildID))+"/emojis/"+seg(string(emojiID)))
}

func (s *EmojiService) Delete(ctx context.Context, guildID, emojiID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/guilds/"+seg(string(guildID))+"/emojis/"+seg(string(emojiID)), nil, nil)
}

// StickerService covers stickers.
type StickerService struct{ c *Client }

func (c *Client) Stickers() *StickerService { return &StickerService{c} }

func (s *StickerService) Get(ctx context.Context, id discord.ID) (*discord.Sticker, error) {
	return Get[discord.Sticker](ctx, s.c, "/stickers/"+seg(string(id)))
}

// Create uploads a custom sticker (PNG/APNG/GIF/Lottie, max 500KB).
func (s *StickerService) Create(ctx context.Context, guildID discord.ID, name, description, tags string, file File) (*discord.Sticker, error) {
	var out discord.Sticker
	// The sticker endpoint takes discrete form fields plus the image
	// under the "file" field, not payload_json.
	if err := s.c.DoMultipartForm(ctx, http.MethodPost, "/guilds/"+seg(string(guildID))+"/stickers",
		map[string]string{"name": name, "description": description, "tags": tags}, "file", []File{file}, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

type StickerEdit struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Tags        string `json:"tags,omitempty"`
}

func (s *StickerService) Edit(ctx context.Context, guildID, stickerID discord.ID, p StickerEdit) (*discord.Sticker, error) {
	var out discord.Sticker
	if err := s.c.Do(ctx, http.MethodPatch, "/guilds/"+seg(string(guildID))+"/stickers/"+seg(string(stickerID)), p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *StickerService) Delete(ctx context.Context, guildID, stickerID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/guilds/"+seg(string(guildID))+"/stickers/"+seg(string(stickerID)), nil, nil)
}

func (s *StickerService) GuildList(ctx context.Context, guildID discord.ID) ([]discord.Sticker, error) {
	return GetSlice[discord.Sticker](ctx, s.c, "/guilds/"+seg(string(guildID))+"/stickers")
}

// AuditLogService.
type AuditLogService struct{ c *Client }

func (c *Client) AuditLog() *AuditLogService { return &AuditLogService{c} }

func (s *AuditLogService) Get(ctx context.Context, guildID discord.ID) (*discord.AuditLog, error) {
	return Get[discord.AuditLog](ctx, s.c, "/guilds/"+seg(string(guildID))+"/audit-logs")
}

// AutoModService covers Auto Moderation rules.
type AutoModService struct{ c *Client }

func (c *Client) AutoMod() *AutoModService { return &AutoModService{c} }

func (s *AutoModService) List(ctx context.Context, guildID discord.ID) ([]discord.AutoModRule, error) {
	return GetSlice[discord.AutoModRule](ctx, s.c, "/guilds/"+seg(string(guildID))+"/auto-moderation/rules")
}

func (s *AutoModService) Create(ctx context.Context, guildID discord.ID, r discord.AutoModRule) (*discord.AutoModRule, error) {
	return Post[discord.AutoModRule](ctx, s.c, "/guilds/"+seg(string(guildID))+"/auto-moderation/rules", r)
}

func (s *AutoModService) Delete(ctx context.Context, guildID, ruleID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/guilds/"+seg(string(guildID))+"/auto-moderation/rules/"+seg(string(ruleID)), nil, nil)
}

// ScheduledEventService covers guild scheduled events.
type ScheduledEventService struct{ c *Client }

func (c *Client) ScheduledEvents() *ScheduledEventService { return &ScheduledEventService{c} }

func (s *ScheduledEventService) List(ctx context.Context, guildID discord.ID) ([]discord.ScheduledEvent, error) {
	return GetSlice[discord.ScheduledEvent](ctx, s.c, "/guilds/"+seg(string(guildID))+"/scheduled-events")
}

func (s *ScheduledEventService) Create(ctx context.Context, guildID discord.ID, e discord.ScheduledEvent) (*discord.ScheduledEvent, error) {
	return Post[discord.ScheduledEvent](ctx, s.c, "/guilds/"+seg(string(guildID))+"/scheduled-events", e)
}

func (s *ScheduledEventService) Get(ctx context.Context, guildID, eventID discord.ID) (*discord.ScheduledEvent, error) {
	return Get[discord.ScheduledEvent](ctx, s.c, "/guilds/"+seg(string(guildID))+"/scheduled-events/"+seg(string(eventID)))
}

func (s *ScheduledEventService) Edit(ctx context.Context, guildID, eventID discord.ID, e discord.ScheduledEvent) (*discord.ScheduledEvent, error) {
	var out discord.ScheduledEvent
	if err := s.c.Do(ctx, http.MethodPatch, "/guilds/"+seg(string(guildID))+"/scheduled-events/"+seg(string(eventID)), e, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *ScheduledEventService) Users(ctx context.Context, guildID, eventID discord.ID) ([]discord.User, error) {
	return GetSlice[discord.User](ctx, s.c, "/guilds/"+seg(string(guildID))+"/scheduled-events/"+seg(string(eventID))+"/users")
}

func (s *ScheduledEventService) Delete(ctx context.Context, guildID, eventID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/guilds/"+seg(string(guildID))+"/scheduled-events/"+seg(string(eventID)), nil, nil)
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

func (s *VoiceService) Stage(ctx context.Context, channelID discord.ID) (*discord.StageInstance, error) {
	return Get[discord.StageInstance](ctx, s.c, "/stage-instances/"+seg(string(channelID)))
}

type StageEdit struct {
	Topic        string `json:"topic,omitempty"`
	PrivacyLevel *int   `json:"privacy_level,omitempty"`
}

func (s *VoiceService) EditStage(ctx context.Context, channelID discord.ID, p StageEdit) (*discord.StageInstance, error) {
	var out discord.StageInstance
	if err := s.c.Do(ctx, http.MethodPatch, "/stage-instances/"+seg(string(channelID)), p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *VoiceService) DeleteStage(ctx context.Context, channelID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/stage-instances/"+seg(string(channelID)), nil, nil)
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
