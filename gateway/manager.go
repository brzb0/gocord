package gateway

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/brzb0/gocord/discord"
	"github.com/brzb0/gocord/rest"
)

// maxShards guards against corrupt /gateway/bot responses or mocks
// claiming absurd shard counts (slice + goroutine exhaustion).
const maxShards = 1024

// Manager runs one Conn per shard with automatic sharding.
type Manager struct {
	rest    *rest.Client
	token   string // raw token, never the "Bot "-prefixed form
	intents int
	disp    *Dispatcher

	mu     sync.Mutex
	url    string
	shards int
	conns  []*Conn

	closeOnce sync.Once
	closeCh   chan struct{}
}

// NewManager creates a shard manager. Pass shards=0 for auto (gateway/bot).
// token must be the raw token without the "Bot " prefix.
func NewManager(token string, rc *rest.Client, intents int, shards int, disp *Dispatcher) *Manager {
	return &Manager{token: token, rest: rc, intents: intents, disp: disp, shards: shards, closeCh: make(chan struct{})}
}

// SendVoiceStateUpdate joins (channelID != nil) or leaves a voice channel.
// It targets the shard that owns the guild: shard_id = (guild_id >> 22) % shards.
func (m *Manager) SendVoiceStateUpdate(guildID discord.ID, channelID *discord.ID) error {
	m.mu.Lock()
	n := len(m.conns)
	if n == 0 {
		m.mu.Unlock()
		return fmt.Errorf("gateway: not connected")
	}
	idx := 0
	if v, err := guildID.Uint64(); err == nil && n > 0 {
		idx = int((v >> 22) % uint64(n))
	}
	c := m.conns[idx]
	m.mu.Unlock()
	if c == nil {
		return fmt.Errorf("gateway: shard %d not connected", idx)
	}
	return c.send(OpVoiceStateUpdate, map[string]interface{}{
		"guild_id":   string(guildID),
		"channel_id": channelID,
		"self_mute":  false,
		"self_deaf":  false,
	})
}

func (m *Manager) Dispatcher() *Dispatcher { return m.disp }

// Run blocks until ctx ends.
func (m *Manager) Run(ctx context.Context) error {
	url := defaultGatewayURL
	n := m.shards
	concurrency := 1
	if m.rest != nil {
		if info, err := m.rest.Applications().GatewayBot(ctx); err == nil {
			if validGatewayURL(info.URL) {
				url = info.URL
			}
			if n <= 0 {
				n = info.Shards
			}
			if info.SessionStartLimit.MaxConcurrency > 0 {
				concurrency = info.SessionStartLimit.MaxConcurrency
			}
		}
	}
	if n <= 0 {
		n = 1
	}
	if n > maxShards {
		return fmt.Errorf("gateway: absurd shard count %d (max %d)", n, maxShards)
	}
	if url == "" || !validGatewayURL(url) {
		url = defaultGatewayURL
	}
	m.mu.Lock()
	m.url = url
	m.conns = make([]*Conn, n)
	m.mu.Unlock()
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		var shard *[2]int
		if n > 1 {
			shard = &[2]int{i, n}
		}
		c := NewConn(m.token, url, m.intents, shard, m.disp)
		m.mu.Lock()
		m.conns[i] = c
		m.mu.Unlock()
		wg.Add(1)
		go func(idx int, cc *Conn) {
			defer wg.Done()
			// Respect session_start_limit: one identify per slot per 5s.
			if delay := time.Duration(idx/concurrency) * 5 * time.Second; delay > 0 {
				select {
				case <-runCtx.Done():
					return
				case <-m.closeCh:
					return
				case <-time.After(delay):
				}
			}
			if err := cc.Run(runCtx); err != nil && runCtx.Err() == nil {
				select {
				case errs <- err:
				default:
				}
				cancel()
			}
		}(i, c)
	}
	wg.Wait()
	select {
	case err := <-errs:
		return err
	default:
		return ctx.Err()
	}
}

func (m *Manager) Close() {
	m.closeOnce.Do(func() { close(m.closeCh) })
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.conns {
		if c != nil {
			c.Close()
		}
	}
}
