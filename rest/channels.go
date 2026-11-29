package rest

import (
	"context"
	"net/http"
	"strconv"

	"github.com/brzb0/gocord/discord"
)

// ChannelService covers /channels.
type ChannelService struct{ c *Client }

func (c *Client) Channels() *ChannelService { return &ChannelService{c} }

func (s *ChannelService) Get(ctx context.Context, id discord.ID) (*discord.Channel, error) {
	return Get[discord.Channel](ctx, s.c, "/channels/"+seg(string(id)))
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
	return Post[discord.Channel](ctx, s.c, "/guilds/"+seg(string(guildID))+"/channels", p)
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
	if err := s.c.Do(ctx, http.MethodPatch, "/channels/"+seg(string(id)), p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *ChannelService) Delete(ctx context.Context, id discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/channels/"+seg(string(id)), nil, nil)
}

func (s *ChannelService) Pins(ctx context.Context, channelID discord.ID) ([]discord.Message, error) {
	return GetSlice[discord.Message](ctx, s.c, "/channels/"+seg(string(channelID))+"/pins")
}

// EditPermissions edits a role/member overwrite on a channel.
// OverwriteID is a role or user ID; Type is 0 for role, 1 for member.
func (s *ChannelService) EditPermissions(ctx context.Context, channelID, overwriteID discord.ID, overwriteType int, allow, deny discord.Permissions) error {
	return s.c.Do(ctx, http.MethodPut, "/channels/"+seg(string(channelID))+"/permissions/"+seg(string(overwriteID)), map[string]interface{}{
		"type":  overwriteType,
		"allow": strconv.FormatInt(int64(allow), 10),
		"deny":  strconv.FormatInt(int64(deny), 10),
	}, nil)
}

func (s *ChannelService) DeletePermissions(ctx context.Context, channelID, overwriteID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/channels/"+seg(string(channelID))+"/permissions/"+seg(string(overwriteID)), nil, nil)
}

// FollowedChannel is the result of following an announcement channel.
type FollowedChannel struct {
	ChannelID discord.ID `json:"channel_id"`
	WebhookID discord.ID `json:"webhook_id"`
}

// FollowAnnouncementChannel follows an announcement channel into target.
func (s *ChannelService) FollowAnnouncementChannel(ctx context.Context, channelID, webhookChannelID discord.ID) (*FollowedChannel, error) {
	return Post[FollowedChannel](ctx, s.c, "/channels/"+seg(string(channelID))+"/followers", map[string]string{"webhook_channel_id": string(webhookChannelID)})
}

// GroupDMAddRecipient adds a user to a group DM (access token or OAuth2).
func (s *ChannelService) GroupDMAddRecipient(ctx context.Context, channelID, userID discord.ID, accessToken, nick string) error {
	body := map[string]string{"access_token": accessToken}
	if nick != "" {
		body["nick"] = nick
	}
	return s.c.Do(ctx, http.MethodPut, "/channels/"+seg(string(channelID))+"/recipients/"+seg(string(userID)), body, nil)
}

func (s *ChannelService) GroupDMRemoveRecipient(ctx context.Context, channelID, userID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/channels/"+seg(string(channelID))+"/recipients/"+seg(string(userID)), nil, nil)
}

func (s *ChannelService) Typing(ctx context.Context, channelID discord.ID) error {
	return s.c.Do(ctx, http.MethodPost, "/channels/"+seg(string(channelID))+"/typing", nil, nil)
}
