package voice

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/brzb0/gocord/discord"
)

// serverState pairs the two gateway payloads needed to dial voice.
type serverState struct {
	endpoint string
	token    string
	session  string
}

// Manager tracks one voice Client per guild.
// Join/Leave deliver the gateway Voice State Update through sendOp,
// which the host app wires to its gateway connection.
type Manager struct {
	mu         sync.Mutex
	selfID     discord.ID
	pending    map[string]*serverState
	dialing    map[string]bool
	cancel     map[string]context.CancelFunc
	dialGen    uint64
	conns      map[string]*Client
	sendOp     func(guildID discord.ID, channelID *discord.ID) error
	onPacket   PacketHandler
	onSpeaking func(guildID discord.ID, s Speaking)
}

// NewManager creates a voice manager. sendOp must deliver a gateway
// Voice State Update (op 4); channelID nil means leave.
func NewManager(sendOp func(guildID discord.ID, channelID *discord.ID) error, onPacket PacketHandler, onSpeaking func(guildID discord.ID, s Speaking)) *Manager {
	return &Manager{
		pending:    map[string]*serverState{},
		dialing:    map[string]bool{},
		cancel:     map[string]context.CancelFunc{},
		conns:      map[string]*Client{},
		sendOp:     sendOp,
		onPacket:   onPacket,
		onSpeaking: onSpeaking,
	}
}

// SetUserID records the bot/user id from READY.
func (m *Manager) SetUserID(id discord.ID) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.selfID = id
}

// Join asks the gateway to move us into a voice channel.
func (m *Manager) Join(guildID, channelID discord.ID) error {
	if m.sendOp == nil {
		return fmt.Errorf("voice: no gateway sender wired")
	}
	return m.sendOp(guildID, &channelID)
}

// Leave asks the gateway to drop the voice connection.
func (m *Manager) Leave(guildID discord.ID) error {
	if m.sendOp == nil {
		return fmt.Errorf("voice: no gateway sender wired")
	}
	return m.sendOp(guildID, nil)
}

// HandleServerUpdate ingests VOICE_SERVER_UPDATE payloads. An empty
// endpoint or token cannot be dialed, so any pending state is dropped.
// The gateway keeps no voice retry timer: call Reconnect to try again
// once fresh state arrives.
func (m *Manager) HandleServerUpdate(guildID discord.ID, endpoint, token string) {
	m.mu.Lock()
	if endpoint == "" || token == "" {
		delete(m.pending, string(guildID))
		m.mu.Unlock()
		return
	}
	st := m.pending[string(guildID)]
	if st == nil {
		st = &serverState{}
		m.pending[string(guildID)] = st
	}
	st.endpoint, st.token = endpoint, token
	m.mu.Unlock()
	m.tryConnect(guildID)
}

// HandleStateUpdate ingests VOICE_STATE_UPDATE payloads for our own user.
// A nil channel means we left (or were moved out): the client is closed.
func (m *Manager) HandleStateUpdate(guildID, userID discord.ID, channelID *discord.ID, sessionID string) {
	m.mu.Lock()
	self := m.selfID
	m.mu.Unlock()
	if self == "" || userID != self {
		return
	}
	if channelID == nil {
		m.drop(guildID, true)
		return
	}
	m.mu.Lock()
	st := m.pending[string(guildID)]
	if st == nil {
		st = &serverState{}
		m.pending[string(guildID)] = st
	}
	st.session = sessionID
	m.mu.Unlock()
	m.tryConnect(guildID)
}

// Reconnect re-dials a dropped connection using the retained server
// state. Dial failures and drops keep pending state so this can retry;
// Leave clears it. Reconnect is a no-op while connected or dialing.
func (m *Manager) Reconnect(guildID discord.ID) {
	m.tryConnect(guildID)
}

func (m *Manager) tryConnect(guildID discord.ID) {
	m.mu.Lock()
	if _, dup := m.conns[string(guildID)]; dup {
		m.mu.Unlock()
		return
	}
	if m.dialing[string(guildID)] {
		m.mu.Unlock()
		return
	}
	st, ok := m.pendingUnlocked(guildID)
	if !ok {
		m.mu.Unlock()
		return
	}
	m.dialing[string(guildID)] = true
	m.dialGen++
	gen := m.dialGen
	selfID, onPacket, onSpeaking := m.selfID, m.onPacket, m.onSpeaking
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel[string(guildID)] = cancel
	m.mu.Unlock()
	go func() {
		failed := true
		defer func() {
			m.mu.Lock()
			delete(m.dialing, string(guildID))
			m.mu.Unlock()
			if failed {
				m.mu.Lock()
				if cancel, ok := m.cancel[string(guildID)]; ok {
					delete(m.cancel, string(guildID))
					m.mu.Unlock()
					cancel()
				} else {
					m.mu.Unlock()
				}
			}
		}()
		c, err := Dial(ctx, VoiceConfig{
			Endpoint:  st.endpoint,
			ServerID:  string(guildID),
			UserID:    string(selfID),
			SessionID: st.session,
			Token:     st.token,
		}, onPacket, func(s Speaking) {
			if onSpeaking != nil {
				onSpeaking(guildID, s)
			}
		})
		if err != nil {
			return
		}
		m.mu.Lock()
		if _, dup := m.conns[string(guildID)]; dup || gen != m.dialGen {
			m.mu.Unlock()
			c.Close()
			cancel()
			return
		}
		m.conns[string(guildID)] = c
		m.mu.Unlock()
		failed = false
		c.Run(ctx, func(err error) {
			var fe *FatalError
			if errors.As(err, &fe) {
				m.drop(guildID, true)
				return
			}
			m.drop(guildID, false)
		})
	}()

}

func (m *Manager) pendingUnlocked(guildID discord.ID) (serverState, bool) {
	st, ok := m.pending[string(guildID)]
	if !ok || st.endpoint == "" || st.token == "" || st.session == "" {
		return serverState{}, false
	}
	return *st, true
}

// drop closes the connection. Pending state is kept so Reconnect can
// retry; pass clear=true only when leaving for good.
func (m *Manager) drop(guildID discord.ID, clear bool) {
	m.mu.Lock()
	c, ok := m.conns[string(guildID)]
	delete(m.conns, string(guildID))
	cancel, hasCancel := m.cancel[string(guildID)]
	delete(m.cancel, string(guildID))
	if clear {
		delete(m.pending, string(guildID))
	}
	m.mu.Unlock()
	if hasCancel {
		cancel()
	}
	if ok {
		c.Close()
	}
}

// Conn returns the active voice client for a guild, if any.
func (m *Manager) Conn(guildID discord.ID) (*Client, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.conns[string(guildID)]
	return c, ok
}
