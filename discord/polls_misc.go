package discord

import (
	"encoding/json"
	"strings"
	"time"
)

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

// PollError is returned when a poll cannot be sent as built.
type PollError struct{ What string }

func (e *PollError) Error() string { return "discord: invalid poll: " + e.What }

// PollAnswerIn is one poll option. EmojiName is a unicode emoji
// (e.g. "\U0001F44D") or a custom emoji "name:id".
type PollAnswerIn struct {
	Text      string
	EmojiName string
}

// PollCreate is the payload for creating a poll with a message.
// DurationHours is clamped to 1..768 (32 days); LayoutType defaults to 1.
type PollCreate struct {
	Question         string
	Answers          []PollAnswerIn
	DurationHours    int
	AllowMultiselect bool
	LayoutType       int
}

func (p PollCreate) MarshalJSON() ([]byte, error) {
	if len(p.Answers) < 1 || len(p.Answers) > 10 {
		return nil, &PollError{What: "poll needs 1..10 answers"}
	}
	if p.Question == "" {
		return nil, &PollError{What: "poll needs a question"}
	}
	duration := p.DurationHours
	if duration < 1 {
		duration = 1
	}
	if duration > 768 {
		duration = 768
	}
	layout := p.LayoutType
	if layout == 0 {
		layout = 1
	}
	answers := make([]map[string]interface{}, 0, len(p.Answers))
	for _, a := range p.Answers {
		media := map[string]interface{}{"text": a.Text}
		if a.EmojiName != "" {
			if name, id, ok := strings.Cut(a.EmojiName, ":"); ok {
				media["emoji"] = map[string]string{"name": name, "id": id}
			} else {
				media["emoji"] = map[string]string{"name": a.EmojiName}
			}
		}
		answers = append(answers, map[string]interface{}{"poll_media": media})
	}
	type wire struct {
		Question         map[string]string        `json:"question"`
		Answers          []map[string]interface{} `json:"answers"`
		Duration         int                      `json:"duration,omitempty"`
		AllowMultiselect bool                     `json:"allow_multiselect"`
		LayoutType       int                      `json:"layout_type"`
	}
	return json.Marshal(wire{
		Question:         map[string]string{"text": p.Question},
		Answers:          answers,
		Duration:         duration,
		AllowMultiselect: p.AllowMultiselect,
		LayoutType:       layout,
	})
}

// Entitlement / SKU (monetization).
type Entitlement struct {
	ID             ID         `json:"id"`
	SKUID          ID         `json:"sku_id"`
	ApplicationID  ID         `json:"application_id"`
	UserID         ID         `json:"user_id,omitempty"`
	GuildID        ID         `json:"guild_id,omitempty"`
	Type           int        `json:"type"`
	Deleted        bool       `json:"deleted"`
	StartsAt       *time.Time `json:"starts_at,omitempty"`
	EndsAt         *time.Time `json:"ends_at,omitempty"`
	SubscriptionID *ID        `json:"subscription_id,omitempty"`
	Consumed       bool       `json:"consumed,omitempty"`
}

type SKU struct {
	ID             ID     `json:"id"`
	Type           int    `json:"type"`
	ApplicationID  ID     `json:"application_id"`
	Name           string `json:"name"`
	Slug           string `json:"slug"`
	Flags          int    `json:"flags"`
	DependentSKUID *ID    `json:"dependent_sku_id,omitempty"`
	AccessType     int    `json:"access_type,omitempty"`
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
