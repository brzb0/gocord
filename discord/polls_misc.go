package discord

// Poll objects (message polls).
type Poll struct {
	Question         PollMedia    `json:"question"`
	Answers          []PollAnswer `json:"answers"`
	Expiry           string       `json:"expiry,omitempty"`
	AllowMultiselect bool         `json:"allow_multiselect"`
	LayoutType       int          `json:"layout_type"`
	Results          *PollResults `json:"results,omitempty"`
}

type PollMedia struct {
	Text  *string `json:"text,omitempty"`
	Emoji *Emoji  `json:"emoji,omitempty"`
}

type PollAnswer struct {
	AnswerID int       `json:"answer_id"`
	Media    PollMedia `json:"poll_media"`
}

type PollResults struct {
	IsFinalized  bool              `json:"is_finalized"`
	AnswerCounts []PollAnswerCount `json:"answer_counts"`
}

type PollAnswerCount struct {
	ID      int  `json:"id"`
	Count   int  `json:"count"`
	MeVoted bool `json:"me_voted"`
}

// Entitlement / SKU (monetization).
type Entitlement struct {
	ID            ID   `json:"id"`
	SKUID         ID   `json:"sku_id"`
	ApplicationID ID   `json:"application_id"`
	UserID        ID   `json:"user_id,omitempty"`
	GuildID       ID   `json:"guild_id,omitempty"`
	Type          int  `json:"type"`
	Deleted       bool `json:"deleted"`
}

type SKU struct {
	ID            ID     `json:"id"`
	Type          int    `json:"type"`
	ApplicationID ID     `json:"application_id"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	Flags         int    `json:"flags"`
}

// Soundboard.
type SoundboardSound struct {
	Name      string  `json:"name"`
	SoundID   ID      `json:"sound_id"`
	Volume    float64 `json:"volume"`
	EmojiID   *ID     `json:"emoji_id,omitempty"`
	EmojiName *string `json:"emoji_name,omitempty"`
	GuildID   *ID     `json:"guild_id,omitempty"`
	Available bool    `json:"available,omitempty"`
}

// Guild template.
type GuildTemplate struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Creator     *User   `json:"creator,omitempty"`
}
