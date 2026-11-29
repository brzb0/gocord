package gateway

import (
	"encoding/json"

	"github.com/brzb0/gocord/discord"
)

// Opcodes for the Discord gateway.
const (
	OpDispatch            = 0
	OpHeartbeat           = 1
	OpIdentify            = 2
	OpPresenceUpdate      = 3
	OpVoiceStateUpdate    = 4
	OpResume              = 6
	OpReconnect           = 7
	OpRequestGuildMembers = 8
	OpInvalidSession      = 9
	OpHello               = 10
	OpHeartbeatACK        = 11
)

// Envelope is a raw gateway message.
type Envelope struct {
	Op int             `json:"op"`
	D  json.RawMessage `json:"d"`
	S  *int            `json:"s"`
	T  string          `json:"t"`
}

type Hello struct {
	HeartbeatInterval int `json:"heartbeat_interval"`
}

type Identify struct {
	Token      string             `json:"token"`
	Intents    int                `json:"intents"`
	Properties IdentifyProperties `json:"properties"`
	Compress   bool               `json:"compress,omitempty"`
	Shard      *[2]int            `json:"shard,omitempty"`
}

type IdentifyProperties struct {
	OS      string `json:"os"`
	Browser string `json:"browser"`
	Device  string `json:"device"`
}

type Resume struct {
	Token     string `json:"token"`
	SessionID string `json:"session_id"`
	Seq       int    `json:"seq"`
}

type Ready struct {
	V                int                 `json:"v"`
	User             discord.User        `json:"user"`
	Guilds           []discord.Guild     `json:"guilds"`
	SessionID        string              `json:"session_id"`
	ResumeGatewayURL string              `json:"resume_gateway_url"`
	Shard            *[2]int             `json:"shard,omitempty"`
	Application      discord.Application `json:"application"`
}

// Typed dispatch events (subset covering the majority of the API).
type MessageCreate struct{ discord.Message }
type MessageUpdate struct{ discord.Message }
type MessageDelete struct {
	ID        discord.ID `json:"id"`
	ChannelID discord.ID `json:"channel_id"`
	GuildID   discord.ID `json:"guild_id,omitempty"`
}
type MessageDeleteBulk struct {
	IDs       []discord.ID `json:"ids"`
	ChannelID discord.ID   `json:"channel_id"`
	GuildID   discord.ID   `json:"guild_id,omitempty"`
}
type GuildCreate struct{ discord.Guild }
type GuildUpdate struct{ discord.Guild }
type GuildDelete struct {
	ID          discord.ID `json:"id"`
	Unavailable bool       `json:"unavailable,omitempty"`
}
type GuildMemberAdd struct {
	discord.Member
	GuildID discord.ID `json:"guild_id"`
}
type GuildMemberRemove struct {
	GuildID discord.ID   `json:"guild_id"`
	User    discord.User `json:"user"`
}
type GuildMemberUpdate struct {
	GuildID discord.ID   `json:"guild_id"`
	Roles   []discord.ID `json:"roles"`
	User    discord.User `json:"user"`
	Nick    *string      `json:"nick,omitempty"`
	Avatar  *string      `json:"avatar,omitempty"`
	Pending bool         `json:"pending,omitempty"`
	Mute    bool         `json:"mute,omitempty"`
	Deaf    bool         `json:"deaf,omitempty"`
}
type GuildRoleCreate struct {
	GuildID discord.ID   `json:"guild_id"`
	Role    discord.Role `json:"role"`
}
type GuildRoleUpdate struct {
	GuildID discord.ID   `json:"guild_id"`
	Role    discord.Role `json:"role"`
}
type GuildRoleDelete struct {
	GuildID discord.ID `json:"guild_id"`
	RoleID  discord.ID `json:"role_id"`
}
type ChannelCreate struct{ discord.Channel }
type ChannelUpdate struct{ discord.Channel }
type ChannelDelete struct{ discord.Channel }
type ThreadCreate struct{ discord.Channel }
type InteractionCreate struct{ discord.Interaction }
type VoiceStateUpdate struct{ discord.VoiceState }
type PresenceUpdate struct{ discord.Presence }
type GuildBanAdd struct {
	GuildID discord.ID   `json:"guild_id"`
	User    discord.User `json:"user"`
}
type GuildBanRemove struct {
	GuildID discord.ID   `json:"guild_id"`
	User    discord.User `json:"user"`
}
type MessageReactionAdd struct {
	UserID    discord.ID      `json:"user_id"`
	ChannelID discord.ID      `json:"channel_id"`
	MessageID discord.ID      `json:"message_id"`
	GuildID   discord.ID      `json:"guild_id,omitempty"`
	Member    *discord.Member `json:"member,omitempty"`
	Emoji     discord.Emoji   `json:"emoji"`
}
type TypingStart struct {
	ChannelID discord.ID `json:"channel_id"`
	GuildID   discord.ID `json:"guild_id,omitempty"`
	UserID    discord.ID `json:"user_id"`
	Timestamp int        `json:"timestamp"`
}
type AutoModRuleCreate struct{ discord.AutoModRule }
type ScheduledEventCreate struct{ discord.ScheduledEvent }
