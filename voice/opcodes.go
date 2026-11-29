package voice

import "encoding/json"

// Voice gateway opcodes (v4).
const (
	OpIdentify         = 0
	OpSelectProtocol   = 1
	OpReady            = 2
	OpHeartbeat        = 3
	OpSessionDesc      = 4
	OpSpeaking         = 5
	OpHeartbeatACK     = 6
	OpResume           = 7
	OpHello            = 8
	OpResumed          = 9
	OpClientConnect    = 12
	OpClientDisconnect = 13
)

// Voice close codes that must not be retried.
var fatalCloseCodes = map[int]bool{
	4006: true, // session no longer valid
	4014: true, // disconnected (kicked / session dropped)
}

// Envelope is a voice gateway message.
type Envelope struct {
	Op int             `json:"op"`
	D  json.RawMessage `json:"d"`
}

// Hello starts the heartbeat interval.
type Hello struct {
	HeartbeatInterval float64 `json:"heartbeat_interval"`
}

// Identify starts (or resumes) a voice session.
type Identify struct {
	ServerID string `json:"server_id"`
	UserID   string `json:"user_id"`
	Session  string `json:"session_id"`
	Token    string `json:"token"`
}

// Resume continues a dropped voice session.
type Resume struct {
	ServerID string `json:"server_id"`
	Session  string `json:"session_id"`
	Token    string `json:"token"`
}

// Ready arrives after Identify.
type Ready struct {
	SSRC  uint32   `json:"ssrc"`
	IP    string   `json:"ip"`
	Port  int      `json:"port"`
	Modes []string `json:"modes"`
}

// SelectProtocol chooses UDP transport.
type SelectProtocol struct {
	Protocol string       `json:"protocol"`
	Data     ProtocolData `json:"data"`
}

// ProtocolData is the UDP transport description.
type ProtocolData struct {
	Address string `json:"address"`
	Port    int    `json:"port"`
	Mode    string `json:"mode"`
}

// SessionDescription carries the encryption key.
type SessionDescription struct {
	Mode      string `json:"mode"`
	SecretKey []byte `json:"secret_key"`
}

// Speaking state. Flags: 1 voice, 2 priority, 4? soundshare.
type Speaking struct {
	Speaking int    `json:"speaking"`
	Delay    int    `json:"delay"`
	SSRC     uint32 `json:"ssrc"`
	UserID   string `json:"user_id,omitempty"`
}
