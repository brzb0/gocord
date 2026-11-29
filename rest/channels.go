package rest

import (
	"context"
	"net/http"

	"github.com/brzb0/gocord/discord"
)

// ChannelService covers /channels.
type ChannelService struct{ c *Client }

func (c *Client) Channels() *ChannelService { return &ChannelService{c} }

func (s *ChannelService) Get(ctx context.Context, id discord.ID) (*discord.Channel, error) {
	return Get[discord.Channel](ctx, s.c, "/channels/"+string(id))
}

type ChannelCreate struct {
	Name                 string              `json:"name"`
	Type                 discord.ChannelType `json:"type,omitempty"`
	Topic                string              `json:"topic,omitempty"`
	Bitrate              int                 `json:"bitrate,omitempty"`
	UserLimit            int                 `json:"user_limit,omitempty"`
	RateLimitPerUser     int                 `json:"rate_limit_per_user,omitempty"`
	Position             *int                `json:"position,omitempty"`
	ParentID             discord.ID          `json:"parent_id,omitempty"`
	NSFW                 bool                `json:"nsfw,omitempty"`
	PermissionOverwrites []discord.Overwrite `json:"permission_overwrites,omitempty"`
}

func (s *ChannelService) CreateGuildChannel(ctx context.Context, guildID discord.ID, p ChannelCreate) (*discord.Channel, error) {
	return Post[discord.Channel](ctx, s.c, "/guilds/"+string(guildID)+"/channels", p)
}

func (s *ChannelService) CreateDM(ctx context.Context, recipientID discord.ID) (*discord.Channel, error) {
	return Post[discord.Channel](ctx, s.c, "/users/@me/channels", map[string]string{"recipient_id": string(recipientID)})
}

type ChannelEdit struct {
	Name                *string              `json:"name,omitempty"`
	Type                *discord.ChannelType `json:"type,omitempty"`
	Position            *int                 `json:"position,omitempty"`
	Topic               *string              `json:"topic,omitempty"`
	NSFW                *bool                `json:"nsfw,omitempty"`
	RateLimitPerUser    *int                 `json:"rate_limit_per_user,omitempty"`
	Bitrate             *int                 `json:"bitrate,omitempty"`
	UserLimit           *int                 `json:"user_limit,omitempty"`
	ParentID            *discord.ID          `json:"parent_id,omitempty"`
	Archived            *bool                `json:"archived,omitempty"`
	AutoArchiveDuration *int                 `json:"auto_archive_duration,omitempty"`
	Locked              *bool                `json:"locked,omitempty"`
}

func (s *ChannelService) Edit(ctx context.Context, id discord.ID, p ChannelEdit) (*discord.Channel, error) {
	var out discord.Channel
	if err := s.c.Do(ctx, http.MethodPatch, "/channels/"+string(id), p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *ChannelService) Delete(ctx context.Context, id discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/channels/"+string(id), nil, nil)
}

func (s *ChannelService) Pins(ctx context.Context, channelID discord.ID) ([]discord.Message, error) {
	return GetSlice[discord.Message](ctx, s.c, "/channels/"+string(channelID)+"/pins")
}

func (s *ChannelService) Typing(ctx context.Context, channelID discord.ID) error {
	return s.c.Do(ctx, http.MethodPost, "/channels/"+string(channelID)+"/typing", nil, nil)
}
