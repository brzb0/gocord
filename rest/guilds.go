package rest

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/brzb0/gocord/discord"
)

// GuildService covers /guilds.
type GuildService struct{ c *Client }

func (c *Client) Guilds() *GuildService { return &GuildService{c} }

func (s *GuildService) Get(ctx context.Context, id discord.ID) (*discord.Guild, error) {
	return Get[discord.Guild](ctx, s.c, "/guilds/"+seg(string(id)))
}

func (s *GuildService) Preview(ctx context.Context, id discord.ID) (*discord.GuildPreview, error) {
	return Get[discord.GuildPreview](ctx, s.c, "/guilds/"+seg(string(id))+"/preview")
}

type GuildCreate struct {
	Name                        string     `json:"name"`
	Icon                        string     `json:"icon,omitempty"`
	VerificationLevel           int        `json:"verification_level,omitempty"`
	DefaultMessageNotifications int        `json:"default_message_notifications,omitempty"`
	ExplicitContentFilter       int        `json:"explicit_content_filter,omitempty"`
	AFKChannelID                discord.ID `json:"afk_channel_id,omitempty"`
	AFKTimeout                  int        `json:"afk_timeout,omitempty"`
	SystemChannelID             discord.ID `json:"system_channel_id,omitempty"`
	SystemChannelFlags          int        `json:"system_channel_flags,omitempty"`
}

// Create is retained for backwards compatibility but Discord no longer
// supports guild creation through bot tokens; calls will fail.
// Prefer templates or the developer portal instead.
func (s *GuildService) Create(ctx context.Context, p GuildCreate) (*discord.Guild, error) {
	return Post[discord.Guild](ctx, s.c, "/guilds", p)
}

type GuildEdit struct {
	Name                        *string     `json:"name,omitempty"`
	VerificationLevel           *int        `json:"verification_level,omitempty"`
	DefaultMessageNotifications *int        `json:"default_message_notifications,omitempty"`
	ExplicitContentFilter       *int        `json:"explicit_content_filter,omitempty"`
	AFKChannelID                *discord.ID `json:"afk_channel_id,omitempty"`
	AFKTimeout                  *int        `json:"afk_timeout,omitempty"`
	Icon                        *string     `json:"icon,omitempty"`
	OwnerID                     *discord.ID `json:"owner_id,omitempty"`
	Splash                      *string     `json:"splash,omitempty"`
	Banner                      *string     `json:"banner,omitempty"`
	SystemChannelID             *discord.ID `json:"system_channel_id,omitempty"`
	RulesChannelID              *discord.ID `json:"rules_channel_id,omitempty"`
	PublicUpdatesChannelID      *discord.ID `json:"public_updates_channel_id,omitempty"`
	PreferredLocale             *string     `json:"preferred_locale,omitempty"`
	Description                 *string     `json:"description,omitempty"`
	PremiumProgressBarEnabled   *bool       `json:"premium_progress_bar_enabled,omitempty"`
}

func (s *GuildService) Edit(ctx context.Context, id discord.ID, p GuildEdit) (*discord.Guild, error) {
	var out discord.Guild
	if err := s.c.Do(ctx, http.MethodPatch, "/guilds/"+seg(string(id)), p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GuildService) Channels(ctx context.Context, guildID discord.ID) ([]discord.Channel, error) {
	return GetSlice[discord.Channel](ctx, s.c, "/guilds/"+seg(string(guildID))+"/channels")
}

func (s *GuildService) GetBan(ctx context.Context, guildID, userID discord.ID) (*discord.Ban, error) {
	return Get[discord.Ban](ctx, s.c, "/guilds/"+seg(string(guildID))+"/bans/"+seg(string(userID)))
}

type BulkBan struct {
	UserIDs []discord.ID `json:"user_ids"`
}

func (s *GuildService) BulkBan(ctx context.Context, guildID discord.ID, userIDs []discord.ID, deleteSeconds int, reason string) error {
	if len(userIDs) > 200 {
		return fmt.Errorf("bulk ban: max 200 users, got %d", len(userIDs))
	}
	if deleteSeconds < 0 {
		deleteSeconds = 0
	}
	if deleteSeconds > 604800 {
		deleteSeconds = 604800
	}
	var headers map[string]string
	if reason != "" {
		headers = map[string]string{"X-Audit-Log-Reason": sanitizeReason(reason)}
	}
	return s.c.DoWithHeaders(ctx, http.MethodPost, "/guilds/"+seg(string(guildID))+"/bulk-ban",
		map[string]interface{}{"user_ids": userIDs, "delete_message_seconds": deleteSeconds}, nil, headers)
}

// ModifyChannelPositions reorders guild channels in bulk.
func (s *GuildService) ModifyChannelPositions(ctx context.Context, guildID discord.ID, positions []ChannelPosition) error {
	return s.c.Do(ctx, http.MethodPatch, "/guilds/"+seg(string(guildID))+"/channels", positions, nil)
}

// ChannelPosition is one entry of a bulk channel reorder.
type ChannelPosition struct {
	ID              discord.ID  `json:"id"`
	Position        *int        `json:"position,omitempty"`
	LockPermissions *bool       `json:"lock_permissions,omitempty"`
	ParentID        *discord.ID `json:"parent_id,omitempty"`
}

// Invites lists the guild invites.
func (s *GuildService) Invites(ctx context.Context, guildID discord.ID) ([]discord.Invite, error) {
	return GetSlice[discord.Invite](ctx, s.c, "/guilds/"+seg(string(guildID))+"/invites")
}

// pruneDays clamps to Discord's 1..30 range.
func pruneDays(days int) int {
	if days < 1 {
		return 1
	}
	if days > 30 {
		return 30
	}
	return days
}

// PruneCount returns how many members would be removed by a prune.
func (s *GuildService) PruneCount(ctx context.Context, guildID discord.ID, days int, includeRoles ...discord.ID) (int, error) {
	v := url.Values{"days": []string{strconv.Itoa(pruneDays(days))}}
	for _, r := range includeRoles {
		v.Add("include_roles", string(r))
	}
	out, err := Get[struct {
		Pruned int `json:"pruned"`
	}](ctx, s.c, "/guilds/"+seg(string(guildID))+"/prune?"+v.Encode())
	if err != nil {
		return 0, err
	}
	return out.Pruned, nil
}

// PruneBegin starts a prune with the given inactivity days.
func (s *GuildService) PruneBegin(ctx context.Context, guildID discord.ID, days int, computeCount bool, includeRoles []discord.ID, reason string) error {
	var headers map[string]string
	if reason != "" {
		headers = map[string]string{"X-Audit-Log-Reason": sanitizeReason(reason)}
	}
	roles := make([]string, 0, len(includeRoles))
	for _, r := range includeRoles {
		roles = append(roles, string(r))
	}
	return s.c.DoWithHeaders(ctx, http.MethodPost, "/guilds/"+seg(string(guildID))+"/prune",
		map[string]interface{}{"days": pruneDays(days), "compute_prune_count": computeCount, "include_roles": roles}, nil, headers)
}

func (s *GuildService) Bans(ctx context.Context, guildID discord.ID) ([]discord.Ban, error) {
	return GetSlice[discord.Ban](ctx, s.c, "/guilds/"+seg(string(guildID))+"/bans")
}

func (s *GuildService) Ban(ctx context.Context, guildID, userID discord.ID, reason string, deleteDays int) error {
	if deleteDays < 0 {
		deleteDays = 0
	}
	if deleteDays > 7 {
		deleteDays = 7
	}
	var body interface{}
	if deleteDays > 0 {
		body = map[string]int{"delete_message_seconds": deleteDays * 86400}
	}
	var headers map[string]string
	if reason != "" {
		headers = map[string]string{"X-Audit-Log-Reason": sanitizeReason(reason)}
	}
	return s.c.DoWithHeaders(ctx, http.MethodPut, "/guilds/"+seg(string(guildID))+"/bans/"+seg(string(userID)), body, nil, headers)
}

func (s *GuildService) Unban(ctx context.Context, guildID, userID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/guilds/"+seg(string(guildID))+"/bans/"+seg(string(userID)), nil, nil)
}

func (s *GuildService) Leave(ctx context.Context, guildID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/users/@me/guilds/"+seg(string(guildID)), nil, nil)
}

// MemberService covers guild members.
type MemberService struct{ c *Client }

func (c *Client) Members() *MemberService { return &MemberService{c} }

func (s *MemberService) Get(ctx context.Context, guildID, userID discord.ID) (*discord.Member, error) {
	return Get[discord.Member](ctx, s.c, "/guilds/"+seg(string(guildID))+"/members/"+seg(string(userID)))
}

func (s *MemberService) Me(ctx context.Context, guildID discord.ID) (*discord.Member, error) {
	return Get[discord.Member](ctx, s.c, "/guilds/"+seg(string(guildID))+"/members/@me")
}

func (s *MemberService) List(ctx context.Context, guildID discord.ID, limit int, after discord.ID) ([]discord.Member, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	v := url.Values{}
	v.Set("limit", strconv.Itoa(limit))
	if after != "" {
		v.Set("after", string(after))
	}
	path := "/guilds/" + seg(string(guildID)) + "/members"
	if len(v) > 0 {
		path += "?" + v.Encode()
	}
	return GetSlice[discord.Member](ctx, s.c, path)
}

type MemberEdit struct {
	Nick                       *string      `json:"nick,omitempty"`
	Roles                      []discord.ID `json:"roles,omitempty"`
	Mute                       *bool        `json:"mute,omitempty"`
	Deaf                       *bool        `json:"deaf,omitempty"`
	ChannelID                  *discord.ID  `json:"channel_id,omitempty"`
	CommunicationDisabledUntil *string      `json:"communication_disabled_until,omitempty"`
}

func (s *MemberService) Edit(ctx context.Context, guildID, userID discord.ID, p MemberEdit) (*discord.Member, error) {
	var out discord.Member
	if err := s.c.Do(ctx, http.MethodPatch, "/guilds/"+seg(string(guildID))+"/members/"+seg(string(userID)), p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *MemberService) Remove(ctx context.Context, guildID, userID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/guilds/"+seg(string(guildID))+"/members/"+seg(string(userID)), nil, nil)
}

func (s *MemberService) AddRole(ctx context.Context, guildID, userID, roleID discord.ID) error {
	return s.c.Do(ctx, http.MethodPut, "/guilds/"+seg(string(guildID))+"/members/"+seg(string(userID))+"/roles/"+seg(string(roleID)), nil, nil)
}

func (s *MemberService) RemoveRole(ctx context.Context, guildID, userID, roleID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/guilds/"+seg(string(guildID))+"/members/"+seg(string(userID))+"/roles/"+seg(string(roleID)), nil, nil)
}

// RoleService covers guild roles.
type RoleService struct{ c *Client }

func (c *Client) Roles() *RoleService { return &RoleService{c} }

func (s *RoleService) List(ctx context.Context, guildID discord.ID) ([]discord.Role, error) {
	return GetSlice[discord.Role](ctx, s.c, "/guilds/"+seg(string(guildID))+"/roles")
}

type RoleParams struct {
	Name        string `json:"name,omitempty"`
	Permissions string `json:"permissions,omitempty"`
	Color       *int   `json:"color,omitempty"`
	Hoist       *bool  `json:"hoist,omitempty"`
	Mentionable *bool  `json:"mentionable,omitempty"`
}

func (s *RoleService) Create(ctx context.Context, guildID discord.ID, p RoleParams) (*discord.Role, error) {
	return Post[discord.Role](ctx, s.c, "/guilds/"+seg(string(guildID))+"/roles", p)
}

func (s *RoleService) Edit(ctx context.Context, guildID, roleID discord.ID, p RoleParams) (*discord.Role, error) {
	var out discord.Role
	if err := s.c.Do(ctx, http.MethodPatch, "/guilds/"+seg(string(guildID))+"/roles/"+seg(string(roleID)), p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *RoleService) Delete(ctx context.Context, guildID, roleID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/guilds/"+seg(string(guildID))+"/roles/"+seg(string(roleID)), nil, nil)
}
