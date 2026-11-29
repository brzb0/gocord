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

// VoiceServerUpdate carries the voice endpoint and token.
type VoiceServerUpdate struct {
	Token    string     `json:"token"`
	Endpoint *string    `json:"endpoint"`
	GuildID  discord.ID `json:"guild_id"`
}
type PresenceUpdate struct{ discord.Presence }
type GuildBanAdd struct {
	GuildID discord.ID   `json:"guild_id"`
	User    discord.User `json:"user"`
}
type GuildBanRemove struct {
	GuildID discord.ID   `json:"guild_id"`
	User    discord.User `json:"user"`
}
type IntegrationCreate struct {
	discord.Integration
	GuildID discord.ID `json:"guild_id"`
}
type IntegrationUpdate struct {
	discord.Integration
	GuildID discord.ID `json:"guild_id"`
}
type IntegrationDelete struct {
	ID            discord.ID  `json:"id"`
	GuildID       discord.ID  `json:"guild_id"`
	ApplicationID *discord.ID `json:"application_id,omitempty"`
}
type InviteCreate struct {
	ChannelID discord.ID    `json:"channel_id"`
	Code      string        `json:"code"`
	CreatedAt string        `json:"created_at"`
	GuildID   discord.ID    `json:"guild_id,omitempty"`
	Inviter   *discord.User `json:"inviter,omitempty"`
	MaxAge    int           `json:"max_age"`
	MaxUses   int           `json:"max_uses"`
	Temporary bool          `json:"temporary"`
	Uses      int           `json:"uses"`
}
type InviteDelete struct {
	ChannelID discord.ID `json:"channel_id"`
	GuildID   discord.ID `json:"guild_id,omitempty"`
	Code      string     `json:"code"`
}
type UserUpdate struct{ discord.User }
type WebhooksUpdate struct {
	GuildID   discord.ID `json:"guild_id"`
	ChannelID discord.ID `json:"channel_id"`
}
type StageInstanceCreate struct{ discord.StageInstance }
type StageInstanceUpdate struct{ discord.StageInstance }
type StageInstanceDelete struct{ discord.StageInstance }
type MessagePollVoteAdd struct {
	UserID    discord.ID `json:"user_id"`
	ChannelID discord.ID `json:"channel_id"`
	MessageID discord.ID `json:"message_id"`
	GuildID   discord.ID `json:"guild_id,omitempty"`
	AnswerID  int        `json:"answer_id"`
}
type MessagePollVoteRemove struct {
	UserID    discord.ID `json:"user_id"`
	ChannelID discord.ID `json:"channel_id"`
	MessageID discord.ID `json:"message_id"`
	GuildID   discord.ID `json:"guild_id,omitempty"`
	AnswerID  int        `json:"answer_id"`
}
type EntitlementCreate struct{ discord.Entitlement }
type EntitlementUpdate struct{ discord.Entitlement }
type EntitlementDelete struct{ discord.Entitlement }
type MessageReactionRemove struct {
	UserID    discord.ID    `json:"user_id"`
	ChannelID discord.ID    `json:"channel_id"`
	MessageID discord.ID    `json:"message_id"`
	GuildID   discord.ID    `json:"guild_id,omitempty"`
	Emoji     discord.Emoji `json:"emoji"`
}
type MessageReactionRemoveAll struct {
	ChannelID discord.ID `json:"channel_id"`
	MessageID discord.ID `json:"message_id"`
	GuildID   discord.ID `json:"guild_id,omitempty"`
}
type MessageReactionRemoveEmoji struct {
	ChannelID discord.ID    `json:"channel_id"`
	GuildID   discord.ID    `json:"guild_id,omitempty"`
	MessageID discord.ID    `json:"message_id"`
	Emoji     discord.Emoji `json:"emoji"`
}
type ApplicationCommandPermissionsUpdate struct {
	ID            discord.ID `json:"id"`
	ApplicationID discord.ID `json:"application_id"`
	GuildID       discord.ID `json:"guild_id"`
}
type MessageReactionAdd struct {
	UserID    discord.ID      `json:"user_id"`
	ChannelID discord.ID      `json:"channel_id"`
	MessageID discord.ID      `json:"message_id"`
	GuildID   discord.ID      `json:"guild_id,omitempty"`
	Member    *discord.Member `json:"member,omitempty"`
	Emoji     discord.Emoji   `json:"emoji"`
}
type ThreadUpdate struct{ discord.Channel }
type ThreadDelete struct{ discord.Channel }
type ThreadListSync struct {
	GuildID    discord.ID             `json:"guild_id"`
	ChannelIDs []discord.ID           `json:"channel_ids,omitempty"`
	Threads    []discord.Channel      `json:"threads"`
	Members    []discord.ThreadMember `json:"members"`
}
type ThreadMemberUpdate struct {
	discord.ThreadMember
	GuildID discord.ID `json:"guild_id"`
}
type ThreadMembersUpdate struct {
	GuildID          discord.ID             `json:"guild_id"`
	ChannelID        discord.ID             `json:"channel_id"`
	MemberCount      int                    `json:"member_count"`
	AddedMembers     []discord.ThreadMember `json:"added_members,omitempty"`
	RemovedMemberIDs []discord.ID           `json:"removed_member_ids,omitempty"`
}
type ChannelPinsUpdate struct {
	GuildID          discord.ID `json:"guild_id,omitempty"`
	ChannelID        discord.ID `json:"channel_id"`
	LastPinTimestamp *string    `json:"last_pin_timestamp,omitempty"`
}
type GuildAuditLogEntryCreate struct {
	discord.AuditLogEntry
	GuildID discord.ID `json:"guild_id"`
}
type GuildEmojisUpdate struct {
	GuildID discord.ID      `json:"guild_id"`
	Emojis  []discord.Emoji `json:"emojis"`
}
type GuildStickersUpdate struct {
	GuildID  discord.ID        `json:"guild_id"`
	Stickers []discord.Sticker `json:"stickers"`
}
type GuildIntegrationsUpdate struct {
	GuildID discord.ID `json:"guild_id"`
}
type GuildMembersChunk struct {
	GuildID    discord.ID       `json:"guild_id"`
	Members    []discord.Member `json:"members"`
	ChunkIndex int              `json:"chunk_index"`
	ChunkCount int              `json:"chunk_count"`
	Nonce      *string          `json:"nonce,omitempty"`
}
type TypingStart struct {
	ChannelID discord.ID `json:"channel_id"`
	GuildID   discord.ID `json:"guild_id,omitempty"`
	UserID    discord.ID `json:"user_id"`
	Timestamp int        `json:"timestamp"`
}
type AutoModRuleCreate struct{ discord.AutoModRule }
type AutoModRuleUpdate struct{ discord.AutoModRule }
type AutoModRuleDelete struct{ discord.AutoModRule }
type AutoModActionExecution struct {
	GuildID              discord.ID            `json:"guild_id"`
	Action               discord.AutoModAction `json:"action"`
	RuleID               discord.ID            `json:"rule_id"`
	RuleTriggerType      int                   `json:"rule_trigger_type"`
	UserID               discord.ID            `json:"user_id"`
	ChannelID            discord.ID            `json:"channel_id,omitempty"`
	MessageID            discord.ID            `json:"message_id,omitempty"`
	AlertSystemMessageID discord.ID            `json:"alert_system_message_id,omitempty"`
	Content              string                `json:"content,omitempty"`
	MatchedKeyword       *string               `json:"matched_keyword,omitempty"`
	MatchedContent       *string               `json:"matched_content,omitempty"`
}
type ScheduledEventCreate struct{ discord.ScheduledEvent }
type ScheduledEventUpdate struct{ discord.ScheduledEvent }
type ScheduledEventDelete struct{ discord.ScheduledEvent }
type ScheduledEventUserAdd struct {
	GuildScheduledEventID discord.ID `json:"guild_scheduled_event_id"`
	GuildID               discord.ID `json:"guild_id"`
	UserID                discord.ID `json:"user_id"`
}
type ScheduledEventUserRemove struct {
	GuildScheduledEventID discord.ID `json:"guild_scheduled_event_id"`
	GuildID               discord.ID `json:"guild_id"`
	UserID                discord.ID `json:"user_id"`
}
