package discord

import "time"

// Guild is a Discord guild object.
type Guild struct {
	ID                          ID                `json:"id"`
	Name                        string            `json:"name"`
	Icon                        *string           `json:"icon"`
	IconHash                    *string           `json:"icon_hash,omitempty"`
	Splash                      *string           `json:"splash,omitempty"`
	DiscoverySplash             *string           `json:"discovery_splash,omitempty"`
	OwnerID                     ID                `json:"owner_id,omitempty"`
	AFKChannelID                *ID               `json:"afk_channel_id,omitempty"`
	AFKTimeout                  int               `json:"afk_timeout,omitempty"`
	WidgetEnabled               bool              `json:"widget_enabled,omitempty"`
	WidgetChannelID             *ID               `json:"widget_channel_id,omitempty"`
	VerificationLevel           VerificationLevel `json:"verification_level,omitempty"`
	DefaultMessageNotifications int               `json:"default_message_notifications,omitempty"`
	ExplicitContentFilter       int               `json:"explicit_content_filter,omitempty"`
	Roles                       []Role            `json:"roles,omitempty"`
	Emojis                      []Emoji           `json:"emojis,omitempty"`
	Features                    []string          `json:"features,omitempty"`
	MFALevel                    MFALevel          `json:"mfa_level,omitempty"`
	ApplicationID               *ID               `json:"application_id,omitempty"`
	SystemChannelID             *ID               `json:"system_channel_id,omitempty"`
	SystemChannelFlags          int               `json:"system_channel_flags,omitempty"`
	RulesChannelID              *ID               `json:"rules_channel_id,omitempty"`
	MaxPresences                *int              `json:"max_presences,omitempty"`
	MaxMembers                  int               `json:"max_members,omitempty"`
	VanityURLCode               *string           `json:"vanity_url_code,omitempty"`
	Description                 *string           `json:"description,omitempty"`
	Banner                      *string           `json:"banner,omitempty"`
	PremiumTier                 PremiumTier       `json:"premium_tier,omitempty"`
	PremiumSubscriptionCount    int               `json:"premium_subscription_count,omitempty"`
	PreferredLocale             string            `json:"preferred_locale,omitempty"`
	PublicUpdatesChannelID      *ID               `json:"public_updates_channel_id,omitempty"`
	MaxVideoChannelUsers        int               `json:"max_video_channel_users,omitempty"`
	MaxStageVideoChannelUsers   int               `json:"max_stage_video_channel_users,omitempty"`
	NSFWLevel                   NSFWLevel         `json:"nsfw_level,omitempty"`
	Stickers                    []Sticker         `json:"stickers,omitempty"`
	PremiumProgressBarEnabled   bool              `json:"premium_progress_bar_enabled,omitempty"`
	MemberCount                 int               `json:"member_count,omitempty"`
	Large                       bool              `json:"large,omitempty"`
	Unavailable                 bool              `json:"unavailable,omitempty"`
	Members                     []Member          `json:"members,omitempty"`
	VoiceStates                 []VoiceState      `json:"voice_states,omitempty"`
	Channels                    []Channel         `json:"channels,omitempty"`
	Threads                     []Channel         `json:"threads,omitempty"`
	JoinedAt                    *time.Time        `json:"joined_at,omitempty"`
}

// Role is a Discord role object.
type Role struct {
	ID           ID        `json:"id"`
	Name         string    `json:"name"`
	Color        int       `json:"color"`
	Hoist        bool      `json:"hoist"`
	Icon         *string   `json:"icon,omitempty"`
	UnicodeEmoji *string   `json:"unicode_emoji,omitempty"`
	Position     int       `json:"position"`
	Permissions  string    `json:"permissions"`
	Managed      bool      `json:"managed"`
	Mentionable  bool      `json:"mentionable"`
	Tags         *RoleTags `json:"tags,omitempty"`
	Flags        int       `json:"flags,omitempty"`
}

func (r Role) PermissionsValue() Permissions {
	var p Permissions
	for _, c := range r.Permissions {
		if c < 48 || c > 57 {
			break
		}
		p = p*10 + Permissions(c-48)
	}
	return p
}

type RoleTags struct {
	BotID             ID        `json:"bot_id,omitempty"`
	IntegrationID     ID        `json:"integration_id,omitempty"`
	PremiumSubscriber *struct{} `json:"premium_subscriber,omitempty"`
}

// Member is a guild member object.
type Member struct {
	User                       *User      `json:"user,omitempty"`
	Nick                       *string    `json:"nick,omitempty"`
	Avatar                     *string    `json:"avatar,omitempty"`
	Roles                      []ID       `json:"roles"`
	JoinedAt                   time.Time  `json:"joined_at"`
	PremiumSince               *time.Time `json:"premium_since,omitempty"`
	Deaf                       bool       `json:"deaf"`
	Mute                       bool       `json:"mute"`
	Flags                      int        `json:"flags"`
	Pending                    bool       `json:"pending,omitempty"`
	Permissions                *string    `json:"permissions,omitempty"`
	CommunicationDisabledUntil *time.Time `json:"communication_disabled_until,omitempty"`
}

// Ban is a guild ban object.
type Ban struct {
	Reason string `json:"reason,omitempty"`
	User   User   `json:"user"`
}

// GuildPreview is a guild preview object.
type GuildPreview struct {
	ID              ID        `json:"id"`
	Name            string    `json:"name"`
	Icon            *string   `json:"icon"`
	Splash          *string   `json:"splash,omitempty"`
	DiscoverySplash *string   `json:"discovery_splash,omitempty"`
	Emojis          []Emoji   `json:"emojis"`
	Features        []string  `json:"features"`
	Stickers        []Sticker `json:"stickers"`
	Description     *string   `json:"description,omitempty"`
}

// Integration, widgets, onboarding, welcome screen.
type Integration struct {
	ID      ID                 `json:"id"`
	Name    string             `json:"name"`
	Type    string             `json:"type"`
	Enabled bool               `json:"enabled"`
	Account IntegrationAccount `json:"account"`
}

type IntegrationAccount struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
