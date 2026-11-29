package builders

import (
	"github.com/brzb0/gocord/discord"
	"github.com/brzb0/gocord/rest"
)

// Message is a fluent message builder.
type Message struct {
	params rest.SendParams
}

func NewMessage() *Message { return &Message{} }

func (m *Message) Content(s string) *Message { m.params.Content = s; return m }
func (m *Message) TTS(v bool) *Message       { m.params.TTS = v; return m }
func (m *Message) Flags(f int) *Message      { m.params.Flags = f; return m }
func (m *Message) Ephemeral() *Message       { m.params.Flags |= 64; return m }

func (m *Message) AddEmbed(e discord.Embed) *Message {
	m.params.Embeds = append(m.params.Embeds, e)
	return m
}

func (m *Message) AddComponentRow(components ...discord.Component) *Message {
	m.params.Components = append(m.params.Components, discord.Component{Type: discord.ComponentActionRow, Components: components})
	return m
}

func (m *Message) AllowedMentions(a discord.AllowedMentions) *Message {
	m.params.AllowedMentions = &a
	return m
}

func (m *Message) ReplyTo(channelID, messageID discord.ID) *Message {
	m.params.MessageReference = &rest.MessageReference{ChannelID: channelID, MessageID: messageID}
	return m
}

func (m *Message) Build() rest.SendParams { return m.params }

// Embed is a fluent embed builder.
type Embed struct{ e discord.Embed }

func NewEmbed() *Embed { return &Embed{} }

func (b *Embed) Title(s string) *Embed       { b.e.Title = s; return b }
func (b *Embed) Description(s string) *Embed { b.e.Description = s; return b }
func (b *Embed) URL(s string) *Embed         { b.e.URL = s; return b }
func (b *Embed) Color(c int) *Embed          { b.e.Color = c; return b }
func (b *Embed) Footer(text, icon string) *Embed {
	b.e.Footer = &discord.EmbedFooter{Text: text, IconURL: icon}
	return b
}
func (b *Embed) Author(name, url, icon string) *Embed {
	b.e.Author = &discord.EmbedAuthor{Name: name, URL: url, IconURL: icon}
	return b
}
func (b *Embed) Field(name, value string, inline bool) *Embed {
	b.e.Fields = append(b.e.Fields, discord.EmbedField{Name: name, Value: value, Inline: inline})
	return b
}
func (b *Embed) Image(url string) *Embed     { b.e.Image = &discord.EmbedMedia{URL: url}; return b }
func (b *Embed) Thumbnail(url string) *Embed { b.e.Thumbnail = &discord.EmbedMedia{URL: url}; return b }
func (b *Embed) Build() discord.Embed        { return b.e }

// Button helpers.
func Button(style discord.ButtonStyle, label, customID string) discord.Component {
	return discord.Component{Type: discord.ComponentButton, Style: int(style), Label: label, CustomID: customID}
}

func LinkButton(label, url string) discord.Component {
	return discord.Component{Type: discord.ComponentButton, Style: int(discord.ButtonLink), Label: label, URL: url}
}

// Command is a fluent slash-command builder.
type Command struct{ c discord.ApplicationCommand }

func NewCommand(name, description string) *Command {
	return &Command{c: discord.ApplicationCommand{Name: name, Description: description, Type: discord.AppCommandChatInput}}
}

func (b *Command) Option(o discord.ApplicationCommandOption) *Command {
	b.c.Options = append(b.c.Options, o)
	return b
}
func (b *Command) NSFW() *Command                    { b.c.NSFW = true; return b }
func (b *Command) NoDM() *Command                    { f := false; b.c.DMPermission = &f; return b }
func (b *Command) Build() discord.ApplicationCommand { return b.c }

func StringOption(name, desc string, required bool) discord.ApplicationCommandOption {
	return discord.ApplicationCommandOption{Type: discord.OptionString, Name: name, Description: desc, Required: required}
}

func IntOption(name, desc string, required bool) discord.ApplicationCommandOption {
	return discord.ApplicationCommandOption{Type: discord.OptionInteger, Name: name, Description: desc, Required: required}
}

func UserOption(name, desc string, required bool) discord.ApplicationCommandOption {
	return discord.ApplicationCommandOption{Type: discord.OptionUser, Name: name, Description: desc, Required: required}
}

// Poll is a fluent poll builder. Duration is in hours (1..768).
type Poll struct{ p discord.PollCreate }

func NewPoll(question string) *Poll {
	return &Poll{p: discord.PollCreate{Question: question, LayoutType: 1}}
}

func (b *Poll) Answer(text string) *Poll {
	b.p.Answers = append(b.p.Answers, discord.PollAnswerIn{Text: text})
	return b
}

func (b *Poll) AnswerWithEmoji(text, emoji string) *Poll {
	b.p.Answers = append(b.p.Answers, discord.PollAnswerIn{Text: text, EmojiName: emoji})
	return b
}
func (b *Poll) DurationHours(h int) *Poll     { b.p.DurationHours = h; return b }
func (b *Poll) Multiselect() *Poll            { b.p.AllowMultiselect = true; return b }
func (b *Poll) Build() discord.PollCreate     { return b.p }
func (b *Poll) BuildPtr() *discord.PollCreate { p := b.p; return &p }

// ComponentsV2Flag marks a message as using the components-V2 system.
// Once sent with this flag, content/embeds stop working for that message.
const ComponentsV2Flag = 1 << 15

// TextDisplay renders markdown text (components V2).
func TextDisplay(content string) discord.Component {
	return discord.Component{Type: discord.ComponentTextDisplay, Content: content}
}

// Separator adds vertical padding (components V2).
func Separator(divider bool, spacing int) discord.Component {
	return discord.Component{Type: discord.ComponentSeparator, Divider: &divider, Spacing: &spacing}
}

// Section displays text alongside one accessory component (V2).
func Section(accessory discord.Component, texts ...string) discord.Component {
	comps := make([]discord.Component, 0, len(texts))
	for _, t := range texts {
		comps = append(comps, TextDisplay(t))
	}
	acc := accessory
	return discord.Component{Type: discord.ComponentSection, Components: comps, Accessory: &acc}
}

// Container groups components with an optional accent color (V2).
func Container(accentColor *int, components ...discord.Component) discord.Component {
	return discord.Component{Type: discord.ComponentContainer, AccentColor: accentColor, Components: components}
}
