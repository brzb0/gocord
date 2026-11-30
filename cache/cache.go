package cache

import (
	"sync"
	"time"

	"github.com/brzb0/gocord/discord"
)

// MemoryCache is a thread-safe in-memory store fed by Gateway events.
// Each map has its own lock so a large GUILD_CREATE does not starve
// channel/member/role readers. Returned pointers are shared snapshots and
// must NOT be mutated by callers. Copy-on-write updates (e.g.
// StoreChannelLastMessage) replace the stored pointer, so previously
// returned pointers keep their old values.
type MemoryCache struct {
	guildMu     sync.RWMutex
	guilds      map[string]*discord.Guild
	stamps      map[string]time.Time
	unavail     map[string]bool
	chanGuildMu sync.RWMutex
	chanGuild   map[string]string
	chanMu      sync.RWMutex
	channels    map[string]*discord.Channel
	memberMu    sync.RWMutex
	members     map[string]map[string]*discord.Member
	roleMu      sync.RWMutex
	roles       map[string]map[string]*discord.Role
	voiceMu     sync.RWMutex
	voices      map[string]map[string]*discord.VoiceState
	userMu      sync.RWMutex
	users       map[string]*discord.User
	selfMu      sync.RWMutex
	self        *discord.User
}

func New() *MemoryCache {
	return &MemoryCache{
		guilds:    map[string]*discord.Guild{},
		stamps:    map[string]time.Time{},
		unavail:   map[string]bool{},
		chanGuild: map[string]string{},
		voices:    map[string]map[string]*discord.VoiceState{},
		channels:  map[string]*discord.Channel{},
		members:   map[string]map[string]*discord.Member{},
		users:     map[string]*discord.User{},
		roles:     map[string]map[string]*discord.Role{},
	}
}

func (c *MemoryCache) SetSelf(u *discord.User) {
	c.selfMu.Lock()
	c.self = u
	c.selfMu.Unlock()
	if u != nil {
		c.userMu.Lock()
		c.users[string(u.ID)] = u
		c.userMu.Unlock()
	}
}

func (c *MemoryCache) Self() *discord.User {
	c.selfMu.RLock()
	defer c.selfMu.RUnlock()
	return c.self
}

func (c *MemoryCache) User(id discord.ID) (*discord.User, bool) {
	c.userMu.RLock()
	defer c.userMu.RUnlock()
	u, ok := c.users[string(id)]
	return u, ok
}

func (c *MemoryCache) StoreGuild(g *discord.Guild) {
	if g == nil {
		return
	}
	// Copy on store: the caller keeps owning its slices, so mutating
	// the input afterwards cannot corrupt the cache.
	cp := *g
	cp.Members = append([]discord.Member(nil), g.Members...)
	cp.Channels = append([]discord.Channel(nil), g.Channels...)
	cp.Threads = append([]discord.Channel(nil), g.Threads...)
	cp.Roles = append([]discord.Role(nil), g.Roles...)
	g = &cp
	gid := string(g.ID)
	c.guildMu.Lock()
	c.guilds[gid] = g
	c.stamps[gid] = time.Now()
	delete(c.unavail, gid)
	c.guildMu.Unlock()
	c.chanGuildMu.Lock()
	for i := range g.Channels {
		c.chanGuild[string(g.Channels[i].ID)] = gid
	}
	c.chanGuildMu.Unlock()
	for i := range g.Channels {
		ch := g.Channels[i]
		cp := ch
		c.chanMu.Lock()
		c.channels[string(ch.ID)] = &cp
		c.chanMu.Unlock()
	}
	for i := range g.Members {
		m := g.Members[i]
		if m.User == nil {
			continue
		}
		cp := m
		cu := *m.User
		cp.User = &cu
		uid := string(m.User.ID)
		c.memberMu.Lock()
		if c.members[gid] == nil {
			c.members[gid] = map[string]*discord.Member{}
		}
		c.members[gid][uid] = &cp
		c.memberMu.Unlock()
		c.userMu.Lock()
		c.users[uid] = &cu
		c.userMu.Unlock()
	}
	for i := range g.Roles {
		r := g.Roles[i]
		cp := r
		c.roleMu.Lock()
		if c.roles[gid] == nil {
			c.roles[gid] = map[string]*discord.Role{}
		}
		c.roles[gid][string(r.ID)] = &cp
		c.roleMu.Unlock()
	}
}

// UpdateGuild merges a GUILD_UPDATE payload, which omits members, channels,
// threads and roles. Cached detail is preserved when the update carries none.
func (c *MemoryCache) UpdateGuild(g *discord.Guild) {
	if g == nil {
		return
	}
	if old, ok := c.Guild(g.ID); ok {
		if len(g.Members) == 0 {
			g.Members = old.Members
		}
		if len(g.Channels) == 0 {
			g.Channels = old.Channels
		}
		if len(g.Threads) == 0 {
			g.Threads = old.Threads
		}
		if len(g.Roles) == 0 {
			g.Roles = old.Roles
		}
	}
	c.StoreGuild(g)
}

// SetUnavailable marks a guild as transiently unavailable (outage blip).
// Unlike RemoveGuild it keeps all cached data.
func (c *MemoryCache) SetUnavailable(id discord.ID, u bool) {
	c.guildMu.Lock()
	defer c.guildMu.Unlock()
	if u {
		c.unavail[string(id)] = true
	} else {
		delete(c.unavail, string(id))
	}
}

// IsUnavailable reports a transient outage marker (see SetUnavailable).
func (c *MemoryCache) IsUnavailable(id discord.ID) bool {
	c.guildMu.RLock()
	defer c.guildMu.RUnlock()
	return c.unavail[string(id)]
}

// SyncGuilds evicts cached guilds absent from a READY guild list.
// READY guilds are unavailable skeletons, so this never stores them:
// full data arrives via GUILD_CREATE. Only guilds untouched since the
// sync started are evicted, so a concurrent GUILD_CREATE wins the race.
func (c *MemoryCache) SyncGuilds(gs []discord.Guild) {
	start := time.Now()
	keep := make(map[string]bool, len(gs))
	for i := range gs {
		keep[string(gs[i].ID)] = true
	}
	c.guildMu.RLock()
	var drop []string
	for id := range c.guilds {
		if keep[id] {
			continue
		}
		if ts, ok := c.stamps[id]; ok && !ts.Before(start) {
			continue
		}
		drop = append(drop, id)
	}
	c.guildMu.RUnlock()
	for _, id := range drop {
		c.RemoveGuild(discord.ID(id))
	}
}

func (c *MemoryCache) RemoveGuild(id discord.ID) {
	gid := string(id)
	c.guildMu.Lock()
	delete(c.guilds, gid)
	delete(c.stamps, gid)
	delete(c.unavail, gid)
	c.guildMu.Unlock()
	c.chanGuildMu.Lock()
	var dropCh []string
	for ch, g := range c.chanGuild {
		if g == gid {
			dropCh = append(dropCh, ch)
		}
	}
	for _, ch := range dropCh {
		delete(c.chanGuild, ch)
	}
	c.chanGuildMu.Unlock()
	c.chanMu.Lock()
	for _, ch := range dropCh {
		delete(c.channels, ch)
	}
	c.chanMu.Unlock()
	c.memberMu.Lock()
	victims := c.members[gid]
	delete(c.members, gid)
	c.voiceMu.Lock()
	delete(c.voices, gid)
	c.voiceMu.Unlock()
	still := map[string]bool{}
	for _, ms := range c.members {
		for uid := range ms {
			still[uid] = true
		}
	}
	c.memberMu.Unlock()
	if len(victims) > 0 {
		c.userMu.Lock()
		for uid := range victims {
			if !still[uid] {
				delete(c.users, uid)
			}
		}
		c.userMu.Unlock()
	}
	c.roleMu.Lock()
	delete(c.roles, gid)
	c.roleMu.Unlock()
}

func (c *MemoryCache) Guild(id discord.ID) (*discord.Guild, bool) {
	c.guildMu.RLock()
	defer c.guildMu.RUnlock()
	g, ok := c.guilds[string(id)]
	return g, ok
}

func (c *MemoryCache) StoreChannel(ch *discord.Channel) {
	if ch == nil {
		return
	}
	cp := *ch
	ch = &cp
	if ch.GuildID != "" {
		c.chanGuildMu.Lock()
		c.chanGuild[string(ch.ID)] = string(ch.GuildID)
		c.chanGuildMu.Unlock()
	}
	c.chanMu.Lock()
	defer c.chanMu.Unlock()
	c.channels[string(ch.ID)] = ch
}

// StoreChannelLastMessage updates LastMessageID from MESSAGE_CREATE.
func (c *MemoryCache) StoreChannelLastMessage(channelID, messageID discord.ID) {
	c.chanMu.RLock()
	_, ok := c.channels[string(channelID)]
	c.chanMu.RUnlock()
	if !ok {
		return
	}
	c.chanMu.Lock()
	defer c.chanMu.Unlock()
	if ch, ok := c.channels[string(channelID)]; ok {
		cp := *ch
		cp.LastMessageID = &messageID
		c.channels[string(channelID)] = &cp
	}
}

func (c *MemoryCache) Channel(id discord.ID) (*discord.Channel, bool) {
	c.chanMu.RLock()
	defer c.chanMu.RUnlock()
	ch, ok := c.channels[string(id)]
	return ch, ok
}

func (c *MemoryCache) RemoveChannel(id discord.ID) {
	c.chanGuildMu.Lock()
	delete(c.chanGuild, string(id))
	c.chanGuildMu.Unlock()
	c.chanMu.Lock()
	defer c.chanMu.Unlock()
	delete(c.channels, string(id))
}

func (c *MemoryCache) StoreMember(guildID discord.ID, m *discord.Member) {
	if m == nil || m.User == nil {
		return
	}
	cp := *m
	cu := *m.User
	cp.User = &cu
	m = &cp
	uid := string(m.User.ID)
	c.memberMu.Lock()
	if c.members[string(guildID)] == nil {
		c.members[string(guildID)] = map[string]*discord.Member{}
	}
	c.members[string(guildID)][uid] = m
	c.memberMu.Unlock()
	c.userMu.Lock()
	c.users[uid] = cp.User
	c.userMu.Unlock()
}

func (c *MemoryCache) DeleteMember(guildID, userID discord.ID) {
	c.memberMu.Lock()
	defer c.memberMu.Unlock()
	delete(c.members[string(guildID)], string(userID))
}

func (c *MemoryCache) Member(guildID, userID discord.ID) (*discord.Member, bool) {
	c.memberMu.RLock()
	defer c.memberMu.RUnlock()
	m, ok := c.members[string(guildID)][string(userID)]
	return m, ok
}

func (c *MemoryCache) StoreRole(guildID discord.ID, r *discord.Role) {
	if r == nil {
		return
	}
	cp := *r
	r = &cp
	c.roleMu.Lock()
	defer c.roleMu.Unlock()
	if c.roles[string(guildID)] == nil {
		c.roles[string(guildID)] = map[string]*discord.Role{}
	}
	c.roles[string(guildID)][string(r.ID)] = r
}

func (c *MemoryCache) DeleteRole(guildID, roleID discord.ID) {
	c.roleMu.Lock()
	defer c.roleMu.Unlock()
	delete(c.roles[string(guildID)], string(roleID))
}

func (c *MemoryCache) Role(guildID, roleID discord.ID) (*discord.Role, bool) {
	c.roleMu.RLock()
	defer c.roleMu.RUnlock()
	r, ok := c.roles[string(guildID)][string(roleID)]
	return r, ok
}

// StoreVoiceState upserts one voice state; a copy is stored so the
// caller cannot mutate cached state.
func (c *MemoryCache) StoreVoiceState(guildID discord.ID, vs *discord.VoiceState) {
	if vs == nil {
		return
	}
	cp := *vs
	c.voiceMu.Lock()
	defer c.voiceMu.Unlock()
	if c.voices[string(guildID)] == nil {
		c.voices[string(guildID)] = map[string]*discord.VoiceState{}
	}
	c.voices[string(guildID)][string(vs.UserID)] = &cp
}

// DeleteVoiceState removes a voice state (user left all voice channels).
func (c *MemoryCache) DeleteVoiceState(guildID, userID discord.ID) {
	c.voiceMu.Lock()
	defer c.voiceMu.Unlock()
	delete(c.voices[string(guildID)], string(userID))
}

// SyncVoiceStates replaces a guild's voice map with a fresh snapshot
// ( GUILD_CREATE carries the full occupant list).
func (c *MemoryCache) SyncVoiceStates(guildID discord.ID, states []discord.VoiceState) {
	m := make(map[string]*discord.VoiceState, len(states))
	for i := range states {
		cp := states[i]
		m[string(cp.UserID)] = &cp
	}
	c.voiceMu.Lock()
	defer c.voiceMu.Unlock()
	c.voices[string(guildID)] = m
}

// VoiceState returns one user's voice state, if cached.
func (c *MemoryCache) VoiceState(guildID, userID discord.ID) (*discord.VoiceState, bool) {
	c.voiceMu.RLock()
	defer c.voiceMu.RUnlock()
	vs, ok := c.voices[string(guildID)][string(userID)]
	return vs, ok
}

// GuildVoiceStates lists everyone currently in voice for a guild.
func (c *MemoryCache) GuildVoiceStates(guildID discord.ID) []*discord.VoiceState {
	c.voiceMu.RLock()
	defer c.voiceMu.RUnlock()
	ms := c.voices[string(guildID)]
	out := make([]*discord.VoiceState, 0, len(ms))
	for _, vs := range ms {
		out = append(out, vs)
	}
	return out
}

func (c *MemoryCache) Guilds() []*discord.Guild {
	c.guildMu.RLock()
	defer c.guildMu.RUnlock()
	out := make([]*discord.Guild, 0, len(c.guilds))
	for _, g := range c.guilds {
		out = append(out, g)
	}
	return out
}
