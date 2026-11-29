package rest

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/brzb0/gocord/discord"
)

// ThreadService covers thread endpoints.
type ThreadService struct{ c *Client }

func (c *Client) Threads() *ThreadService { return &ThreadService{c} }

func (s *ThreadService) StartFromMessage(ctx context.Context, channelID, messageID discord.ID, name string, autoArchive int) (*discord.Channel, error) {
	return Post[discord.Channel](ctx, s.c, "/channels/"+seg(string(channelID))+"/messages/"+seg(string(messageID))+"/threads", map[string]interface{}{"name": name, "auto_archive_duration": autoArchive})
}

func (s *ThreadService) Start(ctx context.Context, channelID discord.ID, name string, typ discord.ChannelType, autoArchive int) (*discord.Channel, error) {
	return Post[discord.Channel](ctx, s.c, "/channels/"+seg(string(channelID))+"/threads", map[string]interface{}{"name": name, "type": typ, "auto_archive_duration": autoArchive})
}

func (s *ThreadService) Join(ctx context.Context, threadID discord.ID) error {
	return s.c.Do(ctx, http.MethodPut, "/channels/"+seg(string(threadID))+"/thread-members/@me", nil, nil)
}

func (s *ThreadService) Leave(ctx context.Context, threadID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/channels/"+seg(string(threadID))+"/thread-members/@me", nil, nil)
}

type ActiveThreads struct {
	Threads []discord.Channel      `json:"threads"`
	Members []discord.ThreadMember `json:"members"`
}

func (s *ThreadService) AddMember(ctx context.Context, threadID, userID discord.ID) error {
	return s.c.Do(ctx, http.MethodPut, "/channels/"+seg(string(threadID))+"/thread-members/"+seg(string(userID)), nil, nil)
}

func (s *ThreadService) RemoveMember(ctx context.Context, threadID, userID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/channels/"+seg(string(threadID))+"/thread-members/"+seg(string(userID)), nil, nil)
}

func (s *ThreadService) GetMember(ctx context.Context, threadID, userID discord.ID) (*discord.ThreadMember, error) {
	return Get[discord.ThreadMember](ctx, s.c, "/channels/"+seg(string(threadID))+"/thread-members/"+seg(string(userID)))
}

func (s *ThreadService) ListMembers(ctx context.Context, threadID discord.ID) ([]discord.ThreadMember, error) {
	return GetSlice[discord.ThreadMember](ctx, s.c, "/channels/"+seg(string(threadID))+"/thread-members")
}

// Archived lists public or private archived threads.
// kind must be "public" or "private"; joined threads use ArchivedJoined.
func (s *ThreadService) Archived(ctx context.Context, channelID discord.ID, kind string) (ActiveThreads, error) {
	if kind != "public" && kind != "private" {
		return ActiveThreads{}, fmt.Errorf("threads: archived kind must be public or private, got %q", kind)
	}
	var out ActiveThreads
	err := s.c.Do(ctx, http.MethodGet, "/channels/"+seg(string(channelID))+"/threads/archived/"+kind, nil, &out)
	return out, err
}

// ArchivedJoined lists private archived threads the bot has joined.
func (s *ThreadService) ArchivedJoined(ctx context.Context, channelID discord.ID) (ActiveThreads, error) {
	var out ActiveThreads
	err := s.c.Do(ctx, http.MethodGet, "/channels/"+seg(string(channelID))+"/users/@me/threads/archived/private", nil, &out)
	return out, err
}

func (s *ThreadService) Active(ctx context.Context, guildID discord.ID) (ActiveThreads, error) {
	var out ActiveThreads
	err := s.c.Do(ctx, http.MethodGet, "/guilds/"+seg(string(guildID))+"/threads/active", nil, &out)
	return out, err
}

// InviteService covers invites.
type InviteService struct{ c *Client }

func (c *Client) Invites() *InviteService { return &InviteService{c} }

type InviteCreate struct {
	MaxAge    int  `json:"max_age,omitempty"`
	MaxUses   int  `json:"max_uses,omitempty"`
	Temporary bool `json:"temporary,omitempty"`
	Unique    bool `json:"unique,omitempty"`
}

func (s *InviteService) Create(ctx context.Context, channelID discord.ID, p InviteCreate) (*discord.Invite, error) {
	return Post[discord.Invite](ctx, s.c, "/channels/"+seg(string(channelID))+"/invites", p)
}

func (s *InviteService) Get(ctx context.Context, code string, withCounts bool) (*discord.Invite, error) {
	path := "/invites/" + url.PathEscape(code)
	if withCounts {
		path += "?with_counts=true"
	}
	return Get[discord.Invite](ctx, s.c, path)
}

func (s *InviteService) Delete(ctx context.Context, code string) error {
	return s.c.Do(ctx, http.MethodDelete, "/invites/"+url.PathEscape(code), nil, nil)
}

// UserService covers users.
type UserService struct{ c *Client }

func (c *Client) Users() *UserService { return &UserService{c} }

func (s *UserService) Me(ctx context.Context) (*discord.User, error) {
	return Get[discord.User](ctx, s.c, "/users/@me")
}

func (s *UserService) Get(ctx context.Context, id discord.ID) (*discord.User, error) {
	return Get[discord.User](ctx, s.c, "/users/"+seg(string(id)))
}

func (s *UserService) Guilds(ctx context.Context, limit int) ([]discord.Guild, error) {
	v := url.Values{}
	if limit > 0 {
		v.Set("limit", strconv.Itoa(limit))
	}
	path := "/users/@me/guilds"
	if len(v) > 0 {
		path += "?" + v.Encode()
	}
	return GetSlice[discord.Guild](ctx, s.c, path)
}

func (s *MemberService) Search(ctx context.Context, guildID discord.ID, query string, limit int) ([]discord.Member, error) {
	v := url.Values{"query": []string{query}}
	if limit <= 0 {
		limit = 10
	}
	if limit > 1000 {
		limit = 1000
	}
	v.Set("limit", strconv.Itoa(limit))
	return GetSlice[discord.Member](ctx, s.c, "/guilds/"+seg(string(guildID))+"/members/search?"+v.Encode())
}

func (s *UserService) ModifyMe(ctx context.Context, username, avatarDataURI string) (*discord.User, error) {
	body := map[string]string{}
	if username != "" {
		body["username"] = username
	}
	if avatarDataURI != "" {
		body["avatar"] = avatarDataURI
	}
	var out discord.User
	if err := s.c.Do(ctx, http.MethodPatch, "/users/@me", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *UserService) GuildMember(ctx context.Context, guildID discord.ID) (*discord.Member, error) {
	return Get[discord.Member](ctx, s.c, "/users/@me/guilds/"+seg(string(guildID))+"/member")
}

func (s *UserService) Connections(ctx context.Context) ([]discord.Connection, error) {
	return GetSlice[discord.Connection](ctx, s.c, "/users/@me/connections")
}
