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
	daves      map[string]*DAVE
	daveOn     map[string]bool
	selfChan   map[string]string
	conns      map[string]*Client
	sendOp     func(guildID discord.ID, channelID *discord.ID) error
	onError    func(guildID discord.ID, err error)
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
		daves:      map[string]*DAVE{},
		daveOn:     map[string]bool{},
		selfChan:   map[string]string{},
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

// EnableDAVE creates a godave E2E session for a guild and attaches it
// to the voice connection on dial. Group membership follows voice
// states; Rotate on membership change to refresh the epoch.
func (m *Manager) EnableDAVE(guildID discord.ID) (*DAVE, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.daveOn[string(guildID)] = true
	if d, ok := m.daves[string(guildID)]; ok {
		return d, nil
	}
	if m.selfID == "" {
		return nil, fmt.Errorf("voice: unknown self user (wait for READY)")
	}
	uid, err := ParseSnowflake(string(m.selfID))
	if err != nil {
		return nil, err
	}
	d, err := NewDAVE(string(guildID), uid)
	if err != nil {
		return nil, err
	}
	m.daves[string(guildID)] = d
	if c, ok := m.conns[string(guildID)]; ok {
		c.SetDAVE(d)
	}
	return d, nil
}

// DisableDAVE closes the DAVE session for a guild. Map mutation
// happens under a single lock; Close/SetDAVE run after unlock.
func (m *Manager) DisableDAVE(guildID discord.ID) {
	m.mu.Lock()
	delete(m.daveOn, string(guildID))
	d, ok := m.daves[string(guildID)]
	delete(m.daves, string(guildID))
	c, hasConn := m.conns[string(guildID)]
	m.mu.Unlock()
	if ok && d != nil {
		_ = d.Close()
	}
	if hasConn {
		c.SetDAVE(nil)
	}
}

// DAVE returns the DAVE session for a guild, if enabled.
func (m *Manager) DAVE(guildID discord.ID) (*DAVE, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.daves[string(guildID)]
	return d, ok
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

// trackDAVE mirrors guild voice membership into the DAVE group session.
// Unknown or unparsable users are ignored; a nil channel means leave.
func (m *Manager) trackDAVE(guildID, userID discord.ID, channelID *discord.ID) {
	m.mu.Lock()
	d, ok := m.daves[string(guildID)]
	self := m.selfID
	selfCh := m.selfChan[string(guildID)]
	m.mu.Unlock()
	if !ok || d == nil {
		return
	}
	if userID == self {
		return
	}
	uid, err := ParseSnowflake(string(userID))
	if err != nil {
		return
	}
	if channelID == nil || selfCh == "" || string(*channelID) != selfCh {
		_ = d.HandleVoiceState(uid, false)
		return
	}
	_ = d.HandleVoiceState(uid, true)
}

// HandleStateUpdate ingests VOICE_STATE_UPDATE payloads for our own user.
// A nil channel means we left (or were moved out): the client is closed.
func (m *Manager) HandleStateUpdate(guildID discord.ID, userID discord.ID, channelID *discord.ID, sessionID string) {
	m.mu.Lock()
	self := m.selfID
	if userID == self {
		if channelID == nil {
			m.selfChan[string(guildID)] = ""
		} else {
			m.selfChan[string(guildID)] = string(*channelID)
		}
	}
	m.mu.Unlock()
	// trackDAVE runs after selfChan is current so peers are evaluated
	// against the right channel on both self and peer updates.
	m.trackDAVE(guildID, userID, channelID)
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
	m.ensureDAVE(guildID, channelID)
	m.tryConnect(guildID)
}

// ensureDAVE creates the DAVE session on first join when enabled.
// Sessions are per-guild; membership is filtered to the bot's channel.
func (m *Manager) ensureDAVE(guildID discord.ID, channelID *discord.ID) {
	m.mu.Lock()
	if !m.daveOn[string(guildID)] || channelID == nil {
		m.mu.Unlock()
		return
	}
	if _, ok := m.daves[string(guildID)]; ok {
		m.mu.Unlock()
		return
	}
	if m.selfID == "" {
		m.mu.Unlock()
		return
	}
	uid, err := ParseSnowflake(string(m.selfID))
	m.mu.Unlock()
	if err != nil {
		m.reportErr(guildID, fmt.Errorf("voice: bad self id: %w", err))
		return
	}
	d, err := NewDAVE(string(guildID), uid)
	if err != nil {
		m.reportErr(guildID, err)
		return
	}
	m.mu.Lock()
	m.daves[string(guildID)] = d
	if c, ok := m.conns[string(guildID)]; ok {
		c.SetDAVE(d)
	}
	m.mu.Unlock()
}

// Reconnect re-dials a dropped connection using the retained server
// state. Dial failures and drops keep pending state so this can retry;
// Leave clears it. Reconnect is a no-op while connected or dialing.
// OnError registers a callback invoked with dial and connection
// failures, so silent reconnect loops become visible to the host app.
func (m *Manager) OnError(fn func(guildID discord.ID, err error)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onError = fn
}

func (m *Manager) reportErr(guildID discord.ID, err error) {
	m.mu.Lock()
	fn := m.onError
	m.mu.Unlock()
	if fn != nil && err != nil {
		fn(guildID, err)
	}
}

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
			if dd, ok := m.DAVE(guildID); ok && dd != nil {
				if uid, err := ParseSnowflake(s.UserID); err == nil {
					dd.HandleSpeaking(s.SSRC, uid)
				}
			}
			if onSpeaking != nil {
				onSpeaking(guildID, s)
			}
		})
		if err != nil {
			m.reportErr(guildID, err)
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
		if dd, ok := m.daves[string(guildID)]; ok && dd != nil {
			c.SetDAVE(dd)
		}
		m.mu.Unlock()
		failed = false
		c.Run(ctx, func(err error) {
			m.reportErr(guildID, err)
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
// retry; pass clear=true only when leaving for good. A cleared drop
// also closes and discards the DAVE session: leaving a channel ends
// that call's group, and a later join starts fresh via EnableDAVE.
func (m *Manager) drop(guildID discord.ID, clear bool) {
	m.mu.Lock()
	c, ok := m.conns[string(guildID)]
	delete(m.conns, string(guildID))
	cancel, hasCancel := m.cancel[string(guildID)]
	delete(m.cancel, string(guildID))
	var dd *DAVE
	if clear {
		delete(m.pending, string(guildID))
		dd = m.daves[string(guildID)]
		delete(m.daves, string(guildID))
	}
	m.mu.Unlock()
	if hasCancel {
		cancel()
	}
	if ok {
		c.Close()
	}
	if dd != nil {
		_ = dd.Close()
	}
}

// Conn returns the active voice client for a guild, if any.
func (m *Manager) Conn(guildID discord.ID) (*Client, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.conns[string(guildID)]
	return c, ok
}
