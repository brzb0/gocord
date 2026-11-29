package cache

import (
	"sync"

	"github.com/brzb0/gocord/discord"
)

// MemoryCache is a thread-safe in-memory store fed by Gateway events.
type MemoryCache struct {
	mu       sync.RWMutex
	guilds   map[string]*discord.Guild
	channels map[string]*discord.Channel
	members  map[string]map[string]*discord.Member // guild -> user
	users    map[string]*discord.User
	roles    map[string]map[string]*discord.Role
	self     *discord.User
}

func New() *MemoryCache {
	return &MemoryCache{
		guilds:   map[string]*discord.Guild{},
		channels: map[string]*discord.Channel{},
		members:  map[string]map[string]*discord.Member{},
		users:    map[string]*discord.User{},
		roles:    map[string]map[string]*discord.Role{},
	}
}

func (c *MemoryCache) SetSelf(u *discord.User) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.self = u
	if u != nil {
		c.users[string(u.ID)] = u
	}
}

func (c *MemoryCache) Self() *discord.User {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.self
}

func (c *MemoryCache) StoreGuild(g *discord.Guild) {
	if g == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.guilds[string(g.ID)] = g
	for i := range g.Channels {
		ch := g.Channels[i]
		cp := ch
		c.channels[string(ch.ID)] = &cp
	}
	if c.members[string(g.ID)] == nil {
		c.members[string(g.ID)] = map[string]*discord.Member{}
	}
	for i := range g.Members {
		m := g.Members[i]
		if m.User != nil {
			cp := m
			c.members[string(g.ID)][string(m.User.ID)] = &cp
			c.users[string(m.User.ID)] = m.User
		}
	}
	if c.roles[string(g.ID)] == nil {
		c.roles[string(g.ID)] = map[string]*discord.Role{}
	}
	for i := range g.Roles {
		r := g.Roles[i]
		cp := r
		c.roles[string(g.ID)][string(r.ID)] = &cp
	}
}

func (c *MemoryCache) RemoveGuild(id discord.ID) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.guilds, string(id))
	delete(c.members, string(id))
	delete(c.roles, string(id))
}

func (c *MemoryCache) Guild(id discord.ID) (*discord.Guild, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	g, ok := c.guilds[string(id)]
	return g, ok
}

func (c *MemoryCache) StoreChannel(ch *discord.Channel) {
	if ch == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.channels[string(ch.ID)] = ch
}

func (c *MemoryCache) Channel(id discord.ID) (*discord.Channel, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	ch, ok := c.channels[string(id)]
	return ch, ok
}

func (c *MemoryCache) RemoveChannel(id discord.ID) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.channels, string(id))
}

func (c *MemoryCache) StoreMember(guildID discord.ID, m *discord.Member) {
	if m == nil || m.User == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.members[string(guildID)] == nil {
		c.members[string(guildID)] = map[string]*discord.Member{}
	}
	c.members[string(guildID)][string(m.User.ID)] = m
	c.users[string(m.User.ID)] = m.User
}

func (c *MemoryCache) Member(guildID, userID discord.ID) (*discord.Member, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	m, ok := c.members[string(guildID)][string(userID)]
	return m, ok
}

func (c *MemoryCache) StoreRole(guildID discord.ID, r *discord.Role) {
	if r == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.roles[string(guildID)] == nil {
		c.roles[string(guildID)] = map[string]*discord.Role{}
	}
	c.roles[string(guildID)][string(r.ID)] = r
}

func (c *MemoryCache) Role(guildID, roleID discord.ID) (*discord.Role, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	r, ok := c.roles[string(guildID)][string(roleID)]
	return r, ok
}

func (c *MemoryCache) Guilds() []*discord.Guild {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*discord.Guild, 0, len(c.guilds))
	for _, g := range c.guilds {
		out = append(out, g)
	}
	return out
}
