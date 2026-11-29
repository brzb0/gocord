package discord

import "time"

// Channel is a Discord channel object.
type Channel struct {
	ID                         ID               `json:"id"`
	Type                       ChannelType      `json:"type"`
	GuildID                    ID               `json:"guild_id,omitempty"`
	Position                   int              `json:"position,omitempty"`
	Name                       string           `json:"name,omitempty"`
	Topic                      *string          `json:"topic,omitempty"`
	NSFW                       bool             `json:"nsfw,omitempty"`
	LastMessageID              *ID              `json:"last_message_id,omitempty"`
	Bitrate                    int              `json:"bitrate,omitempty"`
	UserLimit                  int              `json:"user_limit,omitempty"`
	RateLimitPerUser           int              `json:"rate_limit_per_user,omitempty"`
	Recipients                 []User           `json:"recipients,omitempty"`
	Icon                       *string          `json:"icon,omitempty"`
	OwnerID                    ID               `json:"owner_id,omitempty"`
	ApplicationID              ID               `json:"application_id,omitempty"`
	ParentID                   *ID              `json:"parent_id,omitempty"`
	LastPinTimestamp           *time.Time       `json:"last_pin_timestamp,omitempty"`
	RTCRegion                  *string          `json:"rtc_region,omitempty"`
	VideoQualityMode           int              `json:"video_quality_mode,omitempty"`
	MessageCount               int              `json:"message_count,omitempty"`
	MemberCount                int              `json:"member_count,omitempty"`
	ThreadMetadata             *ThreadMetadata  `json:"thread_metadata,omitempty"`
	Member                     *ThreadMember    `json:"member,omitempty"`
	DefaultAutoArchiveDuration int              `json:"default_auto_archive_duration,omitempty"`
	Permissions                *string          `json:"permissions,omitempty"`
	Flags                      int              `json:"flags,omitempty"`
	TotalMessageSent           int              `json:"total_message_sent,omitempty"`
	AvailableTags              []ForumTag       `json:"available_tags,omitempty"`
	AppliedTags                []ID             `json:"applied_tags,omitempty"`
	DefaultReactionEmoji       *DefaultReaction `json:"default_reaction_emoji,omitempty"`
	DefaultSortOrder           *int             `json:"default_sort_order,omitempty"`
	PermissionOverwrites       []Overwrite      `json:"permission_overwrites,omitempty"`
}

func (c *Channel) IsThread() bool {
	switch c.Type {
	case ChannelTypeAnnouncementThread, ChannelTypePublicThread, ChannelTypePrivateThread:
		return true
	}
	return false
}

func (c *Channel) IsDM() bool { return c.Type == ChannelTypeDM || c.Type == ChannelTypeGroupDM }

type ThreadMetadata struct {
	Archived            bool       `json:"archived"`
	AutoArchiveDuration int        `json:"auto_archive_duration"`
	ArchiveTimestamp    time.Time  `json:"archive_timestamp"`
	Locked              bool       `json:"locked"`
	Invitable           bool       `json:"invitable,omitempty"`
	CreateTimestamp     *time.Time `json:"create_timestamp,omitempty"`
}

type ThreadMember struct {
	ID            *ID       `json:"id,omitempty"`
	UserID        *ID       `json:"user_id,omitempty"`
	JoinTimestamp time.Time `json:"join_timestamp"`
	Flags         int       `json:"flags"`
}

type ForumTag struct {
	ID        ID      `json:"id"`
	Name      string  `json:"name"`
	Moderated bool    `json:"moderated"`
	EmojiID   *ID     `json:"emoji_id"`
	EmojiName *string `json:"emoji_name"`
}

type DefaultReaction struct {
	EmojiID   *ID     `json:"emoji_id"`
	EmojiName *string `json:"emoji_name"`
}

type Overwrite struct {
	ID    ID     `json:"id"`
	Type  int    `json:"type"`
	Allow string `json:"allow"`
	Deny  string `json:"deny"`
}

// Message is a Discord message object.
type Message struct {
	ID                ID                    `json:"id"`
	ChannelID         ID                    `json:"channel_id"`
	Author            User                  `json:"author"`
	Content           string                `json:"content"`
	Timestamp         time.Time             `json:"timestamp"`
	EditedTimestamp   *time.Time            `json:"edited_timestamp"`
	TTS               bool                  `json:"tts"`
	MentionEveryone   bool                  `json:"mention_everyone"`
	Mentions          []User                `json:"mentions,omitempty"`
	MentionRoles      []ID                  `json:"mention_roles,omitempty"`
	MentionChannels   []ChannelMention      `json:"mention_channels,omitempty"`
	Attachments       []Attachment          `json:"attachments,omitempty"`
	Embeds            []Embed               `json:"embeds,omitempty"`
	Reactions         []Reaction            `json:"reactions,omitempty"`
	Nonce             interface{}           `json:"nonce,omitempty"`
	Pinned            bool                  `json:"pinned"`
	WebhookID         ID                    `json:"webhook_id,omitempty"`
	Type              MessageType           `json:"type"`
	Activity          *MessageActivity      `json:"activity,omitempty"`
	Application       *MessageApplication   `json:"application,omitempty"`
	ApplicationID     ID                    `json:"application_id,omitempty"`
	Flags             int                   `json:"flags,omitempty"`
	ReferencedMessage *Message              `json:"referenced_message,omitempty"`
	Interaction       *MessageInteraction   `json:"interaction,omitempty"`
	Thread            *Channel              `json:"thread,omitempty"`
	Components        []Component           `json:"components,omitempty"`
	StickerItems      []StickerItem         `json:"sticker_items,omitempty"`
	Poll              *Poll                 `json:"poll,omitempty"`
	Position          *int                  `json:"position,omitempty"`
	RoleSubscription  *RoleSubscriptionData `json:"role_subscription_data,omitempty"`
}

type ChannelMention struct {
	ID      ID          `json:"id"`
	GuildID ID          `json:"guild_id"`
	Type    ChannelType `json:"type"`
	Name    string      `json:"name"`
}

type Attachment struct {
	ID          ID     `json:"id"`
	Filename    string `json:"filename"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	Size        int    `json:"size"`
	URL         string `json:"url"`
	ProxyURL    string `json:"proxy_url"`
	Height      *int   `json:"height,omitempty"`
	Width       *int   `json:"width,omitempty"`
	Ephemeral   bool   `json:"ephemeral,omitempty"`
}

type Embed struct {
	Title       string         `json:"title,omitempty"`
	Type        string         `json:"type,omitempty"`
	Description string         `json:"description,omitempty"`
	URL         string         `json:"url,omitempty"`
	Timestamp   string         `json:"timestamp,omitempty"`
	Color       int            `json:"color,omitempty"`
	Footer      *EmbedFooter   `json:"footer,omitempty"`
	Image       *EmbedMedia    `json:"image,omitempty"`
	Thumbnail   *EmbedMedia    `json:"thumbnail,omitempty"`
	Video       *EmbedMedia    `json:"video,omitempty"`
	Provider    *EmbedProvider `json:"provider,omitempty"`
	Author      *EmbedAuthor   `json:"author,omitempty"`
	Fields      []EmbedField   `json:"fields,omitempty"`
}

type EmbedFooter struct {
	Text         string `json:"text"`
	IconURL      string `json:"icon_url,omitempty"`
	ProxyIconURL string `json:"proxy_icon_url,omitempty"`
}

type EmbedMedia struct {
	URL      string `json:"url"`
	ProxyURL string `json:"proxy_url,omitempty"`
	Height   int    `json:"height,omitempty"`
	Width    int    `json:"width,omitempty"`
}

type EmbedProvider struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url,omitempty"`
}

type EmbedAuthor struct {
	Name         string `json:"name"`
	URL          string `json:"url,omitempty"`
	IconURL      string `json:"icon_url,omitempty"`
	ProxyIconURL string `json:"proxy_icon_url,omitempty"`
}

type EmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

type Reaction struct {
	Count int   `json:"count"`
	Me    bool  `json:"me"`
	Emoji Emoji `json:"emoji"`
}

type MessageActivity struct {
	Type    int    `json:"type"`
	PartyID string `json:"party_id,omitempty"`
}

type MessageApplication struct {
	ID          ID      `json:"id"`
	Name        string  `json:"name,omitempty"`
	Description string  `json:"description,omitempty"`
	Icon        *string `json:"icon,omitempty"`
	CoverImage  *string `json:"cover_image,omitempty"`
}

type MessageInteraction struct {
	ID   ID              `json:"id"`
	Type InteractionType `json:"type"`
	Name string          `json:"name"`
	User User            `json:"user"`
}

type RoleSubscriptionData struct {
	RoleSubscriptionListingID ID     `json:"role_subscription_listing_id"`
	TierName                  string `json:"tier_name"`
	TotalMonthsSubscribed     int    `json:"total_months_subscribed"`
	IsRenewal                 bool   `json:"is_renewal"`
}

// AllowedMentions controls which mentions are parsed.
type AllowedMentions struct {
	Parse       []AllowedMentionType `json:"parse,omitempty"`
	Roles       []ID                 `json:"roles,omitempty"`
	Users       []ID                 `json:"users,omitempty"`
	RepliedUser bool                 `json:"replied_user,omitempty"`
}

// Component is a message, modal or components-V2 element.
// Style holds ButtonStyle for buttons and TextInputStyle for text inputs.
// V2 content/layout components use Content, Accessory, Media, Items,
// Divider, Spacing and AccentColor; send them with the IS_COMPONENTS_V2
// message flag (1 << 15).
type Component struct {
	Type          ComponentType      `json:"type"`
	CustomID      string             `json:"custom_id,omitempty"`
	Disabled      bool               `json:"disabled,omitempty"`
	Style         int                `json:"style,omitempty"`
	Label         string             `json:"label,omitempty"`
	Emoji         *Emoji             `json:"emoji,omitempty"`
	URL           string             `json:"url,omitempty"`
	Options       []SelectOption     `json:"options,omitempty"`
	Placeholder   string             `json:"placeholder,omitempty"`
	MinValues     *int               `json:"min_values,omitempty"`
	MaxValues     *int               `json:"max_values,omitempty"`
	Components    []Component        `json:"components,omitempty"`
	MinLength     *int               `json:"min_length,omitempty"`
	MaxLength     *int               `json:"max_length,omitempty"`
	Required      *bool              `json:"required,omitempty"`
	Value         string             `json:"value,omitempty"`
	Content       string             `json:"content,omitempty"`
	Accessory     *Component         `json:"accessory,omitempty"`
	Media         *ComponentMedia    `json:"media,omitempty"`
	File          *ComponentMedia    `json:"file,omitempty"`
	Items         []ComponentMedia   `json:"items,omitempty"`
	Divider       *bool              `json:"divider,omitempty"`
	Spacing       *int               `json:"spacing,omitempty"`
	AccentColor   *int               `json:"accent_color,omitempty"`
	Description   string             `json:"description,omitempty"`
	Spoiler       bool               `json:"spoiler,omitempty"`
	SKUID         ID                 `json:"sku_id,omitempty"`
	ChannelTypes  []ChannelType      `json:"channel_types,omitempty"`
	DefaultValues []ComponentDefault `json:"default_values,omitempty"`
}

// ComponentMedia is the media/file payload of Thumbnail, MediaGallery
// and File components.
type ComponentMedia struct {
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
	Spoiler     bool   `json:"spoiler,omitempty"`
	Width       int    `json:"width,omitempty"`
	Height      int    `json:"height,omitempty"`
	ContentType string `json:"content_type,omitempty"`
}

// ComponentDefault is a pre-selected default value for select menus.
type ComponentDefault struct {
	ID   ID     `json:"id"`
	Type string `json:"type"`
}

// SelectOption is an option in a string select menu.
type SelectOption struct {
	Label       string `json:"label"`
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
	Emoji       *Emoji `json:"emoji,omitempty"`
	Default     bool   `json:"default,omitempty"`
}
