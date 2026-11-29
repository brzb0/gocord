package gateway

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/brzb0/gocord/rest"
)

// Manager runs one Conn per shard with automatic sharding.
type Manager struct {
	rest    *rest.Client
	token   string
	intents int
	disp    *Dispatcher
	url     string
	shards  int
	conns   []*Conn
}

// NewManager creates a shard manager. Pass shards=0 for auto (gateway/bot).
func NewManager(token string, rc *rest.Client, intents int, shards int, disp *Dispatcher) *Manager {
	return &Manager{token: token, rest: rc, intents: intents, disp: disp, shards: shards}
}

func (m *Manager) Dispatcher() *Dispatcher { return m.disp }

// Run blocks until ctx is done.
func (m *Manager) Run(ctx context.Context) error {
	url := "wss://gateway.discord.gg"
	n := m.shards
	if m.rest != nil {
		if info, err := m.rest.Applications().GatewayBot(ctx); err == nil {
			url = info.URL
			if n <= 0 {
				n = info.Shards
			}
		}
	}
	if n <= 0 {
		n = 1
	}
	if url == "" {
		url = "wss://gateway.discord.gg"
	}
	m.url = url
	m.conns = make([]*Conn, n)
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		var shard *[2]int
		if n > 1 {
			shard = &[2]int{i, n}
		}
		c := NewConn(m.token, url, m.intents, shard, m.disp)
		m.conns[i] = c
		wg.Add(1)
		go func(idx int, cc *Conn) {
			defer wg.Done()
			// Stagger identifies to respect max_concurrency (5s per bucket).
			if idx > 0 {
				time.Sleep(time.Duration(idx*5500) * time.Millisecond)
			}
			if err := cc.Run(ctx); err != nil && ctx.Err() == nil {
				errs <- fmt.Errorf("shard %d: %w", idx, err)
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
	for _, c := range m.conns {
		if c != nil {
			c.Close()
		}
	}
}
