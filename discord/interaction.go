package discord

import "encoding/json"

// ApplicationCommand is a slash/user/message command object.
type ApplicationCommand struct {
	ID                       ID                         `json:"id,omitempty"`
	Type                     ApplicationCommandType     `json:"type,omitempty"`
	ApplicationID            ID                         `json:"application_id,omitempty"`
	GuildID                  ID                         `json:"guild_id,omitempty"`
	Name                     string                     `json:"name"`
	NameLocalizations        map[string]string          `json:"name_localizations,omitempty"`
	Description              string                     `json:"description,omitempty"`
	DescriptionLocalizations map[string]string          `json:"description_localizations,omitempty"`
	Options                  []ApplicationCommandOption `json:"options,omitempty"`
	DefaultMemberPermissions *string                    `json:"default_member_permissions,omitempty"`
	DMPermission             *bool                      `json:"dm_permission,omitempty"`
	DefaultPermission        *bool                      `json:"default_permission,omitempty"`
	NSFW                     bool                       `json:"nsfw,omitempty"`
	Version                  ID                         `json:"version,omitempty"`
}

type ApplicationCommandOption struct {
	Type                     ApplicationCommandOptionType     `json:"type"`
	Name                     string                           `json:"name"`
	NameLocalizations        map[string]string                `json:"name_localizations,omitempty"`
	Description              string                           `json:"description"`
	DescriptionLocalizations map[string]string                `json:"description_localizations,omitempty"`
	Required                 bool                             `json:"required,omitempty"`
	Choices                  []ApplicationCommandOptionChoice `json:"choices,omitempty"`
	Options                  []ApplicationCommandOption       `json:"options,omitempty"`
	ChannelTypes             []ChannelType                    `json:"channel_types,omitempty"`
	MinValue                 interface{}                      `json:"min_value,omitempty"`
	MaxValue                 interface{}                      `json:"max_value,omitempty"`
	MinLength                *int                             `json:"min_length,omitempty"`
	MaxLength                *int                             `json:"max_length,omitempty"`
	Autocomplete             bool                             `json:"autocomplete,omitempty"`
}

type ApplicationCommandOptionChoice struct {
	Name              string            `json:"name"`
	NameLocalizations map[string]string `json:"name_localizations,omitempty"`
	Value             interface{}       `json:"value"`
}

// Interaction is an incoming interaction object.
type Interaction struct {
	ID             ID              `json:"id"`
	ApplicationID  ID              `json:"application_id"`
	Type           InteractionType `json:"type"`
	Data           json.RawMessage `json:"data,omitempty"`
	GuildID        ID              `json:"guild_id,omitempty"`
	ChannelID      ID              `json:"channel_id,omitempty"`
	Channel        *Channel        `json:"channel,omitempty"`
	Member         *Member         `json:"member,omitempty"`
	User           *User           `json:"user,omitempty"`
	Token          string          `json:"token"`
	Version        int             `json:"version"`
	Message        *Message        `json:"message,omitempty"`
	AppPermissions string          `json:"app_permissions,omitempty"`
	Locale         string          `json:"locale,omitempty"`
	GuildLocale    string          `json:"guild_locale,omitempty"`
}

// InteractionDataCommand is the parsed payload for slash commands.
type InteractionDataCommand struct {
	ID       ID                      `json:"id"`
	Name     string                  `json:"name"`
	Type     ApplicationCommandType  `json:"type"`
	Options  []InteractionDataOption `json:"options,omitempty"`
	GuildID  ID                      `json:"guild_id,omitempty"`
	TargetID ID                      `json:"target_id,omitempty"`
}

type InteractionDataOption struct {
	Name    string                       `json:"name"`
	Type    ApplicationCommandOptionType `json:"type"`
	Value   interface{}                  `json:"value,omitempty"`
	Options []InteractionDataOption      `json:"options,omitempty"`
	Focused bool                         `json:"focused,omitempty"`
}

func (in *Interaction) CommandData() (*InteractionDataCommand, error) {
	if in.Data == nil {
		return nil, nil
	}
	var d InteractionDataCommand
	if err := json.Unmarshal(in.Data, &d); err != nil {
		return nil, err
	}
	return &d, nil
}

// InteractionResponse is sent back to Discord.
type InteractionResponse struct {
	Type InteractionCallbackType  `json:"type"`
	Data *InteractionCallbackData `json:"data,omitempty"`
}

type InteractionCallbackData struct {
	TTS             bool                             `json:"tts,omitempty"`
	Content         string                           `json:"content,omitempty"`
	Embeds          []Embed                          `json:"embeds,omitempty"`
	AllowedMentions *AllowedMentions                 `json:"allowed_mentions,omitempty"`
	Flags           int                              `json:"flags,omitempty"`
	Components      []Component                      `json:"components,omitempty"`
	Attachments     []Attachment                     `json:"attachments,omitempty"`
	Choices         []ApplicationCommandOptionChoice `json:"choices,omitempty"`
	CustomID        string                           `json:"custom_id,omitempty"`
	Title           string                           `json:"title,omitempty"`
}

// FollowupMessage is used for followups / edits.
type FollowupMessage struct {
	Content         string           `json:"content,omitempty"`
	Embeds          []Embed          `json:"embeds,omitempty"`
	AllowedMentions *AllowedMentions `json:"allowed_mentions,omitempty"`
	Components      []Component      `json:"components,omitempty"`
	Flags           int              `json:"flags,omitempty"`
	Poll            *PollCreate      `json:"poll,omitempty"`
}
