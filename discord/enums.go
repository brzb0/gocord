package discord

// Permissions is a bitfield of Discord permissions.
type Permissions int64

const (
	PermCreateInstantInvite     Permissions = 1 << 0
	PermKickMembers             Permissions = 1 << 1
	PermBanMembers              Permissions = 1 << 2
	PermAdministrator           Permissions = 1 << 3
	PermManageChannels          Permissions = 1 << 4
	PermManageGuild             Permissions = 1 << 5
	PermAddReactions            Permissions = 1 << 6
	PermViewAuditLog            Permissions = 1 << 7
	PermPrioritySpeaker         Permissions = 1 << 8
	PermStream                  Permissions = 1 << 9
	PermViewChannel             Permissions = 1 << 10
	PermSendMessages            Permissions = 1 << 11
	PermSendTTSMessages         Permissions = 1 << 12
	PermManageMessages          Permissions = 1 << 13
	PermEmbedLinks              Permissions = 1 << 14
	PermAttachFiles             Permissions = 1 << 15
	PermReadMessageHistory      Permissions = 1 << 16
	PermMentionEveryone         Permissions = 1 << 17
	PermUseExternalEmojis       Permissions = 1 << 18
	PermViewGuildInsights       Permissions = 1 << 19
	PermConnect                 Permissions = 1 << 20
	PermSpeak                   Permissions = 1 << 21
	PermMuteMembers             Permissions = 1 << 22
	PermDeafenMembers           Permissions = 1 << 23
	PermMoveMembers             Permissions = 1 << 24
	PermUseVAD                  Permissions = 1 << 25
	PermChangeNickname          Permissions = 1 << 26
	PermManageNicknames         Permissions = 1 << 27
	PermManageRoles             Permissions = 1 << 28
	PermManageWebhooks          Permissions = 1 << 29
	PermManageGuildExpressions  Permissions = 1 << 30
	PermUseApplicationCommands  Permissions = 1 << 31
	PermRequestToSpeak          Permissions = 1 << 32
	PermManageEvents            Permissions = 1 << 33
	PermManageThreads           Permissions = 1 << 34
	PermCreatePublicThreads     Permissions = 1 << 35
	PermCreatePrivateThreads    Permissions = 1 << 36
	PermUseExternalStickers     Permissions = 1 << 37
	PermSendMessagesInThreads   Permissions = 1 << 38
	PermUseEmbeddedActivities   Permissions = 1 << 39
	PermModerateMembers         Permissions = 1 << 40
	PermViewCreatorMonetization Permissions = 1 << 41
	PermUseSoundboard           Permissions = 1 << 42
	PermSendVoiceMessages       Permissions = 1 << 46
	PermSendPolls               Permissions = 1 << 49
)

func (p Permissions) Has(q Permissions) bool { return p&q == q }

// Intent is a Gateway intent bit.
type Intent int

const (
	IntentGuilds                      Intent = 1 << 0
	IntentGuildMembers                Intent = 1 << 1
	IntentGuildModeration             Intent = 1 << 2
	IntentGuildEmojisAndStickers      Intent = 1 << 3
	IntentGuildIntegrations           Intent = 1 << 4
	IntentGuildWebhooks               Intent = 1 << 5
	IntentGuildInvites                Intent = 1 << 6
	IntentGuildVoiceStates            Intent = 1 << 7
	IntentGuildPresences              Intent = 1 << 8
	IntentGuildMessages               Intent = 1 << 9
	IntentGuildMessageReactions       Intent = 1 << 10
	IntentGuildMessageTyping          Intent = 1 << 11
	IntentDirectMessages              Intent = 1 << 12
	IntentDirectMessageReactions      Intent = 1 << 13
	IntentDirectMessageTyping         Intent = 1 << 14
	IntentMessageContent              Intent = 1 << 15
	IntentGuildScheduledEvents        Intent = 1 << 16
	IntentAutoModerationConfiguration Intent = 1 << 20
	IntentAutoModerationExecution     Intent = 1 << 21
	IntentGuildMessagePolls           Intent = 1 << 24
	IntentDirectMessagePolls          Intent = 1 << 25
)

// ChannelType mirrors Discord channel types.
type ChannelType int

const (
	ChannelTypeGuildText          ChannelType = 0
	ChannelTypeDM                 ChannelType = 1
	ChannelTypeGuildVoice         ChannelType = 2
	ChannelTypeGroupDM            ChannelType = 3
	ChannelTypeGuildCategory      ChannelType = 4
	ChannelTypeGuildAnnouncement  ChannelType = 5
	ChannelTypeAnnouncementThread ChannelType = 10
	ChannelTypePublicThread       ChannelType = 11
	ChannelTypePrivateThread      ChannelType = 12
	ChannelTypeGuildStageVoice    ChannelType = 13
	ChannelTypeGuildDirectory     ChannelType = 14
	ChannelTypeGuildForum         ChannelType = 15
	ChannelTypeGuildMedia         ChannelType = 16
)

// MessageType mirrors Discord message types.
type MessageType int

const (
	MessageTypeDefault                             MessageType = 0
	MessageTypeRecipientAdd                        MessageType = 1
	MessageTypeRecipientRemove                     MessageType = 2
	MessageTypeCall                                MessageType = 3
	MessageTypeChannelNameChange                   MessageType = 4
	MessageTypeChannelIconChange                   MessageType = 5
	MessageTypeChannelPinnedMessage                MessageType = 6
	MessageTypeUserJoin                            MessageType = 7
	MessageTypeGuildBoost                          MessageType = 8
	MessageTypeGuildBoostTier1                     MessageType = 9
	MessageTypeGuildBoostTier2                     MessageType = 10
	MessageTypeGuildBoostTier3                     MessageType = 11
	MessageTypeChannelFollowAdd                    MessageType = 12
	MessageTypeGuildDiscoveryDisqualified          MessageType = 14
	MessageTypeGuildDiscoveryRequalified           MessageType = 15
	MessageTypeGuildDiscoveryGracePeriodInitial    MessageType = 16
	MessageTypeGuildDiscoveryGracePeriodFinal      MessageType = 17
	MessageTypeThreadCreated                       MessageType = 18
	MessageTypeReply                               MessageType = 19
	MessageTypeChatInputCommand                    MessageType = 20
	MessageTypeThreadStarterMessage                MessageType = 21
	MessageTypeGuildInviteReminder                 MessageType = 22
	MessageTypeContextMenuCommand                  MessageType = 23
	MessageTypeAutoModerationAction                MessageType = 24
	MessageTypeRoleSubscriptionPurchase            MessageType = 25
	MessageTypeInteractionPremiumUpsell            MessageType = 26
	MessageTypeStageStart                          MessageType = 27
	MessageTypeStageEnd                            MessageType = 28
	MessageTypeStageSpeaker                        MessageType = 29
	MessageTypeStageTopic                          MessageType = 31
	MessageTypeGuildApplicationPremiumSubscription MessageType = 32
)

// InteractionType and callback types.
type InteractionType int

const (
	InteractionPing                           InteractionType = 1
	InteractionApplicationCommand             InteractionType = 2
	InteractionMessageComponent               InteractionType = 3
	InteractionApplicationCommandAutocomplete InteractionType = 4
	InteractionModalSubmit                    InteractionType = 5
	InteractionPrimaryEntryPointCommand       InteractionType = 6
)

type InteractionCallbackType int

const (
	CallbackPong                                 InteractionCallbackType = 1
	CallbackChannelMessageWithSource             InteractionCallbackType = 4
	CallbackDeferredChannelMessageWithSource     InteractionCallbackType = 5
	CallbackDeferredUpdateMessage                InteractionCallbackType = 6
	CallbackUpdateMessage                        InteractionCallbackType = 7
	CallbackApplicationCommandAutocompleteResult InteractionCallbackType = 8
	CallbackModal                                InteractionCallbackType = 9
	CallbackPremiumRequired                      InteractionCallbackType = 10
)

// ApplicationCommandType, option types, component types.
type ApplicationCommandType int

const (
	AppCommandChatInput ApplicationCommandType = 1
	AppCommandUser      ApplicationCommandType = 2
	AppCommandMessage   ApplicationCommandType = 3
)

type ApplicationCommandOptionType int

const (
	OptionSubCommand      ApplicationCommandOptionType = 1
	OptionSubCommandGroup ApplicationCommandOptionType = 2
	OptionString          ApplicationCommandOptionType = 3
	OptionInteger         ApplicationCommandOptionType = 4
	OptionBoolean         ApplicationCommandOptionType = 5
	OptionUser            ApplicationCommandOptionType = 6
	OptionChannel         ApplicationCommandOptionType = 7
	OptionRole            ApplicationCommandOptionType = 8
	OptionMentionable     ApplicationCommandOptionType = 9
	OptionNumber          ApplicationCommandOptionType = 10
	OptionAttachment      ApplicationCommandOptionType = 11
)

type ComponentType int

const (
	ComponentActionRow         ComponentType = 1
	ComponentButton            ComponentType = 2
	ComponentStringSelect      ComponentType = 3
	ComponentTextInput         ComponentType = 4
	ComponentUserSelect        ComponentType = 5
	ComponentRoleSelect        ComponentType = 6
	ComponentMentionableSelect ComponentType = 7
	ComponentChannelSelect     ComponentType = 8
	ComponentSection           ComponentType = 9
	ComponentTextDisplay       ComponentType = 10
	ComponentThumbnail         ComponentType = 11
	ComponentMediaGallery      ComponentType = 12
	ComponentFile              ComponentType = 13
	ComponentSeparator         ComponentType = 14
	ComponentContainer         ComponentType = 17
)

type ButtonStyle int

const (
	ButtonPrimary   ButtonStyle = 1
	ButtonSecondary ButtonStyle = 2
	ButtonSuccess   ButtonStyle = 3
	ButtonDanger    ButtonStyle = 4
	ButtonLink      ButtonStyle = 5
)

type TextInputStyle int

const (
	TextInputShort     TextInputStyle = 1
	TextInputParagraph TextInputStyle = 2
)

// AuditLogEvent, AutoMod, scheduled events, etc.
type AuditLogEvent int

type VerificationLevel int

const (
	VerificationNone     VerificationLevel = 0
	VerificationLow      VerificationLevel = 1
	VerificationMedium   VerificationLevel = 2
	VerificationHigh     VerificationLevel = 3
	VerificationVeryHigh VerificationLevel = 4
)

type MFALevel int

const (
	MFANone     MFALevel = 0
	MFAElevated MFALevel = 1
)

type NSFWLevel int

const (
	NSFWDefault       NSFWLevel = 0
	NSFWExplicit      NSFWLevel = 1
	NSFWSafe          NSFWLevel = 2
	NSFWAgeRestricted NSFWLevel = 3
)

type PremiumTier int

const (
	PremiumNone  PremiumTier = 0
	PremiumTier1 PremiumTier = 1
	PremiumTier2 PremiumTier = 2
	PremiumTier3 PremiumTier = 3
)

type ScheduledEventStatus int

const (
	EventScheduled ScheduledEventStatus = 1
	EventActive    ScheduledEventStatus = 2
	EventCompleted ScheduledEventStatus = 3
	EventCanceled  ScheduledEventStatus = 4
)

type ScheduledEventEntityType int

const (
	EventEntityStageInstance ScheduledEventEntityType = 1
	EventEntityVoice         ScheduledEventEntityType = 2
	EventEntityExternal      ScheduledEventEntityType = 3
)

type WebhookType int

const (
	WebhookIncoming        WebhookType = 1
	WebhookChannelFollower WebhookType = 2
	WebhookApplication     WebhookType = 3
)

type AllowedMentionType string

const (
	MentionRoles    AllowedMentionType = "roles"
	MentionUsers    AllowedMentionType = "users"
	MentionEveryone AllowedMentionType = "everyone"
)
