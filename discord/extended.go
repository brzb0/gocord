package discord

import "time"

// Emoji is a custom Discord emoji.
type Emoji struct {
	ID            *ID     `json:"id"`
	Name          *string `json:"name"`
	Roles         []ID    `json:"roles,omitempty"`
	User          *User   `json:"user,omitempty"`
	RequireColons bool    `json:"require_colons,omitempty"`
	Managed       bool    `json:"managed,omitempty"`
	Animated      bool    `json:"animated,omitempty"`
	Available     bool    `json:"available,omitempty"`
}

func (e Emoji) Mention() string {
	if e.ID == nil || *e.ID == "" {
		if e.Name != nil {
			return *e.Name
		}
		return ""
	}
	name := ""
	if e.Name != nil {
		name = *e.Name
	}
	prefix := "<:"
	if e.Animated {
		prefix = "<a:"
	}
	return prefix + name + ":" + string(*e.ID) + ">"
}

// Sticker objects.
type Sticker struct {
	ID          ID      `json:"id"`
	PackID      ID      `json:"pack_id,omitempty"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Tags        string  `json:"tags"`
	Type        int     `json:"type"`
	FormatType  int     `json:"format_type"`
	Available   bool    `json:"available,omitempty"`
	GuildID     ID      `json:"guild_id,omitempty"`
	User        *User   `json:"user,omitempty"`
	SortValue   int     `json:"sort_value,omitempty"`
}

type StickerItem struct {
	ID         ID     `json:"id"`
	Name       string `json:"name"`
	FormatType int    `json:"format_type"`
}

// Invite object.
type Invite struct {
	Code                     string     `json:"code"`
	Guild                    *Guild     `json:"guild,omitempty"`
	Channel                  *Channel   `json:"channel,omitempty"`
	Inviter                  *User      `json:"inviter,omitempty"`
	TargetType               int        `json:"target_type,omitempty"`
	TargetUser               *User      `json:"target_user,omitempty"`
	ApproximatePresenceCount int        `json:"approximate_presence_count,omitempty"`
	ApproximateMemberCount   int        `json:"approximate_member_count,omitempty"`
	ExpiresAt                *time.Time `json:"expires_at,omitempty"`
	MaxAge                   int        `json:"max_age,omitempty"`
	MaxUses                  int        `json:"max_uses,omitempty"`
	Temporary                bool       `json:"temporary,omitempty"`
	Uses                     int        `json:"uses,omitempty"`
	CreatedAt                *time.Time `json:"created_at,omitempty"`
}

// Webhook object.
type Webhook struct {
	ID            ID          `json:"id"`
	Type          WebhookType `json:"type"`
	GuildID       *ID         `json:"guild_id,omitempty"`
	ChannelID     *ID         `json:"channel_id,omitempty"`
	User          *User       `json:"user,omitempty"`
	Name          *string     `json:"name"`
	Avatar        *string     `json:"avatar"`
	Token         string      `json:"token,omitempty"`
	ApplicationID *ID         `json:"application_id,omitempty"`
	URL           string      `json:"url,omitempty"`
}

// AuditLog objects.
type AuditLog struct {
	Entries  []AuditLogEntry `json:"audit_log_entries"`
	Users    []User          `json:"users"`
	Webhooks []Webhook       `json:"webhooks"`
}

type AuditLogEntry struct {
	TargetID   *string           `json:"target_id"`
	Changes    []AuditLogChange  `json:"changes,omitempty"`
	UserID     *ID               `json:"user_id"`
	ID         ID                `json:"id"`
	ActionType AuditLogEvent     `json:"action_type"`
	Options    map[string]string `json:"options,omitempty"`
	Reason     string            `json:"reason,omitempty"`
}

type AuditLogChange struct {
	NewValue interface{} `json:"new_value,omitempty"`
	OldValue interface{} `json:"old_value,omitempty"`
	Key      string      `json:"key"`
}

// AutoModeration rule.
type AutoModRule struct {
	ID              ID                     `json:"id"`
	GuildID         ID                     `json:"guild_id"`
	Name            string                 `json:"name"`
	CreatorID       ID                     `json:"creator_id"`
	EventType       int                    `json:"event_type"`
	TriggerType     int                    `json:"trigger_type"`
	TriggerMetadata map[string]interface{} `json:"trigger_metadata"`
	Actions         []AutoModAction        `json:"actions"`
	Enabled         bool                   `json:"enabled"`
	ExemptRoles     []ID                   `json:"exempt_roles"`
	ExemptChannels  []ID                   `json:"exempt_channels"`
}

type AutoModAction struct {
	Type     int                    `json:"type"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ScheduledEvent is a guild scheduled event.
type ScheduledEvent struct {
	ID                 ID                       `json:"id"`
	GuildID            ID                       `json:"guild_id"`
	ChannelID          *ID                      `json:"channel_id,omitempty"`
	CreatorID          *ID                      `json:"creator_id,omitempty"`
	Name               string                   `json:"name"`
	Description        *string                  `json:"description,omitempty"`
	ScheduledStartTime time.Time                `json:"scheduled_start_time"`
	ScheduledEndTime   *time.Time               `json:"scheduled_end_time,omitempty"`
	PrivacyLevel       int                      `json:"privacy_level"`
	Status             ScheduledEventStatus     `json:"status"`
	EntityType         ScheduledEventEntityType `json:"entity_type"`
	EntityID           *ID                      `json:"entity_id,omitempty"`
	EntityMetadata     *EventEntityMetadata     `json:"entity_metadata,omitempty"`
	Creator            *User                    `json:"creator,omitempty"`
	UserCount          int                      `json:"user_count,omitempty"`
	Image              *string                  `json:"image,omitempty"`
}

type EventEntityMetadata struct {
	Location string `json:"location,omitempty"`
}

// StageInstance object.
type StageInstance struct {
	ID                    ID     `json:"id"`
	GuildID               ID     `json:"guild_id"`
	ChannelID             ID     `json:"channel_id"`
	Topic                 string `json:"topic"`
	PrivacyLevel          int    `json:"privacy_level"`
	DiscoverableDisabled  bool   `json:"discoverable_disabled"`
	GuildScheduledEventID *ID    `json:"guild_scheduled_event_id,omitempty"`
}

// VoiceRegion object.
type VoiceRegion struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Optimal    bool   `json:"optimal"`
	Deprecated bool   `json:"deprecated"`
	Custom     bool   `json:"custom"`
}

// Application object (bot application).
type Application struct {
	ID                  ID      `json:"id"`
	Name                string  `json:"name"`
	Icon                *string `json:"icon,omitempty"`
	Description         string  `json:"description"`
	BotPublic           bool    `json:"bot_public,omitempty"`
	BotRequireCodeGrant bool    `json:"bot_require_code_grant,omitempty"`
	Owner               *User   `json:"owner,omitempty"`
}

// Presence / voice state (gateway + guild).
type VoiceState struct {
	GuildID   *ID     `json:"guild_id,omitempty"`
	ChannelID *ID     `json:"channel_id"`
	UserID    ID      `json:"user_id"`
	Member    *Member `json:"member,omitempty"`
	SessionID string  `json:"session_id"`
	Deaf      bool    `json:"deaf"`
	Mute      bool    `json:"mute"`
	SelfDeaf  bool    `json:"self_deaf"`
	SelfMute  bool    `json:"self_mute"`
	Suppress  bool    `json:"suppress"`
}

type Presence struct {
	User       User               `json:"user"`
	GuildID    ID                 `json:"guild_id,omitempty"`
	Status     string             `json:"status"`
	Activities []PresenceActivity `json:"activities"`
}

type PresenceActivity struct {
	Name  string  `json:"name"`
	Type  int     `json:"type"`
	State *string `json:"state,omitempty"`
}
