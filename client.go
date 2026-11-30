package gocord

import (
	"context"
	"strings"

	"github.com/brzb0/gocord/cache"
	"github.com/brzb0/gocord/discord"
	"github.com/brzb0/gocord/gateway"
	"github.com/brzb0/gocord/rest"
	"github.com/brzb0/gocord/voice"
)

// Options configures a Client.
type Options struct {
	Token   string
	Intents int
	Shards  int // 0 = auto via /gateway/bot
	NoCache bool
	AppID   discord.ID
}

// Option mutates Options.
type Option func(*Options)

func WithIntents(i discord.Intent) Option {
	return func(o *Options) { o.Intents |= int(i) }
}

func WithShards(n int) Option {
	return func(o *Options) { o.Shards = n }
}

func WithoutCache() Option {
	return func(o *Options) { o.NoCache = true }
}

func WithApplicationID(id discord.ID) Option {
	return func(o *Options) { o.AppID = id }
}

// Client is the high-level gocord handle.
type Client struct {
	rest *rest.Client
	gw   *gateway.Manager
	disp *gateway.Dispatcher
	cach *cache.MemoryCache
	vox  *voice.Manager
	opts Options
}

// New creates a Client. Token may include or omit the "Bot " prefix.
func New(token string, opts ...Option) (*Client, error) {
	o := Options{Token: token}
	for _, fn := range opts {
		fn(&o)
	}
	raw := o.Token
	if strings.HasPrefix(raw, "Bot ") {
		raw = strings.TrimPrefix(raw, "Bot ")
	}
	rc := rest.New(raw, true)
	if o.AppID != "" {
		rc.SetApplicationID(string(o.AppID))
	}
	disp := gateway.NewDispatcher()
	var ch *cache.MemoryCache
	if !o.NoCache {
		ch = cache.New()
		wireCache(disp, ch)
	}
	// The gateway takes the raw token; the "Bot " prefix is HTTP-only
	// and is applied inside rest.Client.
	gw := gateway.NewManager(raw, rc, o.Intents, o.Shards, disp)
	vox := voice.NewManager(gw.SendVoiceStateUpdate, nil, nil)
	c := &Client{rest: rc, gw: gw, disp: disp, cach: ch, vox: vox, opts: o}
	wireVoice(disp, ch, vox)
	return c, nil
}

func wireCache(disp *gateway.Dispatcher, ch *cache.MemoryCache) {
	gateway.On(disp, func(ctx context.Context, e *gateway.Ready) error {
		ch.SetSelf(&e.User)
		ch.SyncGuilds(e.Guilds)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.GuildCreate) error {
		g := e.Guild
		ch.StoreGuild(&g)
		return nil
	})

	gateway.On(disp, func(ctx context.Context, e *gateway.GuildCreate) error {
		g2 := e.Guild
		ch.SyncVoiceStates(g2.ID, g2.VoiceStates)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.VoiceStateUpdate) error {
		if e.GuildID == nil {
			return nil
		}
		if e.ChannelID == nil {
			ch.DeleteVoiceState(*e.GuildID, e.UserID)
			return nil
		}
		vs := e.VoiceState
		ch.StoreVoiceState(*e.GuildID, &vs)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.ChannelCreate) error {
		c := e.Channel
		ch.StoreChannel(&c)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.ChannelUpdate) error {
		c := e.Channel
		ch.StoreChannel(&c)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.ChannelDelete) error {
		c := e.Channel
		ch.RemoveChannel(c.ID)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.GuildUpdate) error {
		g := e.Guild
		ch.UpdateGuild(&g)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.GuildDelete) error {
		if e.Unavailable {
			ch.SetUnavailable(e.ID, true)
			return nil
		}
		ch.RemoveGuild(e.ID)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.ThreadCreate) error {
		c := e.Channel
		ch.StoreChannel(&c)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.ThreadUpdate) error {
		c := e.Channel
		ch.StoreChannel(&c)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.ThreadDelete) error {
		c := e.Channel
		ch.RemoveChannel(c.ID)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.GuildMemberAdd) error {
		m := e.Member
		ch.StoreMember(e.GuildID, &m)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.GuildMemberRemove) error {
		ch.DeleteMember(e.GuildID, e.User.ID)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.GuildMemberUpdate) error {
		if m, ok := ch.Member(e.GuildID, e.User.ID); ok {
			cp := *m
			cp.Roles = e.Roles
			cp.Nick = e.Nick
			if e.Avatar != nil {
				cp.Avatar = e.Avatar
			}
			ch.StoreMember(e.GuildID, &cp)
			return nil
		}
		// Member not cached: store a partial record instead of dropping.
		u := e.User
		ch.StoreMember(e.GuildID, &discord.Member{User: &u, Roles: e.Roles, Nick: e.Nick})
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.GuildRoleCreate) error {
		r := e.Role
		ch.StoreRole(e.GuildID, &r)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.GuildRoleUpdate) error {
		r := e.Role
		ch.StoreRole(e.GuildID, &r)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.GuildRoleDelete) error {
		ch.DeleteRole(e.GuildID, e.RoleID)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.MessageCreate) error {
		ch.StoreChannelLastMessage(e.ChannelID, e.ID)
		return nil
	})
}

// wireVoice routes voice gateway events into the voice manager.
// SetUserID runs on every READY so HandleStateUpdate can identify us
// even with NoCache (ch may be nil).
func wireVoice(disp *gateway.Dispatcher, ch *cache.MemoryCache, vox *voice.Manager) {
	gateway.On(disp, func(ctx context.Context, e *gateway.Ready) error {
		vox.SetUserID(e.User.ID)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.VoiceServerUpdate) error {
		var endpoint string
		if e.Endpoint != nil {
			endpoint = *e.Endpoint
		}
		// A null endpoint means voice is gone: tear the connection down.
		vox.HandleServerUpdate(e.GuildID, endpoint, e.Token)
		return nil
	})
	gateway.On(disp, func(ctx context.Context, e *gateway.VoiceStateUpdate) error {
		if e.GuildID == nil {
			return nil
		}
		vox.HandleStateUpdate(*e.GuildID, e.UserID, e.ChannelID, e.SessionID)
		return nil
	})
}

// VoiceManager returns the per-guild voice manager (always non-nil).
// Join a channel with VoiceManager().Join(guildID, channelID).
func (c *Client) VoiceManager() *voice.Manager { return c.vox }

// REST accessors.
func (c *Client) REST() *rest.Client                     { return c.rest }
func (c *Client) Messages() *rest.MessageService         { return c.rest.Messages() }
func (c *Client) Channels() *rest.ChannelService         { return c.rest.Channels() }
func (c *Client) Guilds() *rest.GuildService             { return c.rest.Guilds() }
func (c *Client) Members() *rest.MemberService           { return c.rest.Members() }
func (c *Client) Roles() *rest.RoleService               { return c.rest.Roles() }
func (c *Client) Threads() *rest.ThreadService           { return c.rest.Threads() }
func (c *Client) Invites() *rest.InviteService           { return c.rest.Invites() }
func (c *Client) Users() *rest.UserService               { return c.rest.Users() }
func (c *Client) Webhooks() *rest.WebhookService         { return c.rest.Webhooks() }
func (c *Client) Interactions() *rest.InteractionService { return c.rest.Interactions() }
func (c *Client) Emojis() *rest.EmojiService             { return c.rest.Emojis() }
func (c *Client) Stickers() *rest.StickerService         { return c.rest.Stickers() }
func (c *Client) AuditLog() *rest.AuditLogService        { return c.rest.AuditLog() }
func (c *Client) AutoMod() *rest.AutoModService          { return c.rest.AutoMod() }
func (c *Client) Events() *rest.ScheduledEventService    { return c.rest.ScheduledEvents() }
func (c *Client) Voice() *rest.VoiceService              { return c.rest.Voice() }
func (c *Client) SKUs() *rest.SKUService                 { return c.rest.SKUs() }
func (c *Client) Entitlements() *rest.EntitlementService { return c.rest.Entitlements() }
func (c *Client) Cache() *cache.MemoryCache              { return c.cach }
func (c *Client) Dispatcher() *gateway.Dispatcher        { return c.disp }

// Run connects to the Gateway and blocks until ctx ends.
func (c *Client) Run(ctx context.Context) error { return c.gw.Run(ctx) }

// Close stops gateway connections.
func (c *Client) Close() { c.gw.Close() }
