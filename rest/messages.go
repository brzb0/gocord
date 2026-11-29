package rest

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/brzb0/gocord/discord"
)

// MessageService covers /channels/:id/messages.
type MessageService struct{ c *Client }

func (c *Client) Messages() *MessageService { return &MessageService{c} }

// SendParams is the JSON body for creating a message.
type SendParams struct {
	Content          string                   `json:"content,omitempty"`
	TTS              bool                     `json:"tts,omitempty"`
	Embeds           []discord.Embed          `json:"embeds,omitempty"`
	AllowedMentions  *discord.AllowedMentions `json:"allowed_mentions,omitempty"`
	Components       []discord.Component      `json:"components,omitempty"`
	Flags            int                      `json:"flags,omitempty"`
	MessageReference *MessageReference        `json:"message_reference,omitempty"`
	Poll             *discord.PollCreate      `json:"poll,omitempty"`
	Attachments      []discord.Attachment     `json:"attachments,omitempty"`
	Files            []File                   `json:"-"`
}

type MessageReference struct {
	MessageID       discord.ID `json:"message_id,omitempty"`
	ChannelID       discord.ID `json:"channel_id,omitempty"`
	GuildID         discord.ID `json:"guild_id,omitempty"`
	FailIfNotExists *bool      `json:"fail_if_not_exists,omitempty"`
}

// uploadRef is the wire shape for multipart attachment refs: Discord
// expects an integer index id, not a snowflake string.
type uploadRef struct {
	ID          int    `json:"id"`
	Filename    string `json:"filename"`
	Description string `json:"description,omitempty"`
}

// messageUploads shadows Attachments with the integer-id wire shape.
type messageUploads struct {
	SendParams
	Attachments []uploadRef `json:"attachments"`
}

func uploadRefs(as []discord.Attachment, files []File) []uploadRef {
	refs := make([]uploadRef, 0, len(files))
	for i, f := range files {
		r := uploadRef{ID: i, Filename: f.Name}
		if i < len(as) {
			if as[i].Filename != "" {
				r.Filename = as[i].Filename
			}
			r.Description = as[i].Description
		}
		refs = append(refs, r)
	}
	return refs
}

func (s *MessageService) Send(ctx context.Context, channelID discord.ID, p SendParams) (*discord.Message, error) {
	path := "/channels/" + seg(string(channelID)) + "/messages"
	if len(p.Files) == 0 {
		return Post[discord.Message](ctx, s.c, path, p)
	}
	var out discord.Message
	if err := s.c.DoMultipart(ctx, http.MethodPost, path, messageUploads{p, uploadRefs(p.Attachments, p.Files)}, p.Files, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *MessageService) Get(ctx context.Context, channelID, messageID discord.ID) (*discord.Message, error) {
	return Get[discord.Message](ctx, s.c, "/channels/"+seg(string(channelID))+"/messages/"+seg(string(messageID)))
}

type EditParams struct {
	Content         *string                  `json:"content,omitempty"`
	Embeds          []discord.Embed          `json:"embeds,omitempty"`
	AllowedMentions *discord.AllowedMentions `json:"allowed_mentions,omitempty"`
	Components      []discord.Component      `json:"components,omitempty"`
	Flags           *int                     `json:"flags,omitempty"`
	Poll            *discord.PollCreate      `json:"poll,omitempty"`
	Attachments     []discord.Attachment     `json:"attachments,omitempty"`
	Files           []File                   `json:"-"`
}

// messageEditUploads mirrors messageUploads for PATCH.
type messageEditUploads struct {
	EditParams
	Attachments []uploadRef `json:"attachments"`
}

func (s *MessageService) Edit(ctx context.Context, channelID, messageID discord.ID, p EditParams) (*discord.Message, error) {
	path := "/channels/" + seg(string(channelID)) + "/messages/" + seg(string(messageID))
	if len(p.Files) == 0 {
		var out discord.Message
		if err := s.c.Do(ctx, http.MethodPatch, path, p, &out); err != nil {
			return nil, err
		}
		return &out, nil
	}
	var out discord.Message
	if err := s.c.DoMultipart(ctx, http.MethodPatch, path, messageEditUploads{p, uploadRefs(p.Attachments, p.Files)}, p.Files, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *MessageService) Delete(ctx context.Context, channelID, messageID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/channels/"+seg(string(channelID))+"/messages/"+seg(string(messageID)), nil, nil)
}

// HistoryQuery paginates channel messages.
type HistoryQuery struct {
	Around discord.ID
	Before discord.ID
	After  discord.ID
	Limit  int
}

func (s *MessageService) History(ctx context.Context, channelID discord.ID, q HistoryQuery) ([]discord.Message, error) {
	v := url.Values{}
	if q.Around != "" {
		v.Set("around", string(q.Around))
	}
	if q.Before != "" {
		v.Set("before", string(q.Before))
	}
	if q.After != "" {
		v.Set("after", string(q.After))
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	v.Set("limit", strconv.Itoa(limit))
	path := "/channels/" + seg(string(channelID)) + "/messages?" + v.Encode()
	return GetSlice[discord.Message](ctx, s.c, path)
}

func (s *MessageService) BulkDelete(ctx context.Context, channelID discord.ID, ids []discord.ID) error {
	if len(ids) < 2 || len(ids) > 100 {
		return fmt.Errorf("bulk delete requires 2-100 ids, got %d", len(ids))
	}
	return s.c.Do(ctx, http.MethodPost, "/channels/"+seg(string(channelID))+"/messages/bulk-delete", map[string]interface{}{"messages": ids}, nil)
}

func (s *MessageService) Pin(ctx context.Context, channelID, messageID discord.ID) error {
	return s.c.Do(ctx, http.MethodPut, "/channels/"+seg(string(channelID))+"/pins/"+seg(string(messageID)), nil, nil)
}

func (s *MessageService) Unpin(ctx context.Context, channelID, messageID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/channels/"+seg(string(channelID))+"/pins/"+seg(string(messageID)), nil, nil)
}

// React adds a reaction (emoji can be unicode or name:id).
func (s *MessageService) React(ctx context.Context, channelID, messageID discord.ID, emoji string) error {
	return s.c.Do(ctx, http.MethodPut, "/channels/"+seg(string(channelID))+"/messages/"+seg(string(messageID))+"/reactions/"+url.PathEscape(emoji)+"/@me", nil, nil)
}

func (s *MessageService) Unreact(ctx context.Context, channelID, messageID discord.ID, emoji string) error {
	return s.c.Do(ctx, http.MethodDelete, "/channels/"+seg(string(channelID))+"/messages/"+seg(string(messageID))+"/reactions/"+url.PathEscape(emoji)+"/@me", nil, nil)
}

func (s *MessageService) Crosspost(ctx context.Context, channelID, messageID discord.ID) (*discord.Message, error) {
	return Post[discord.Message](ctx, s.c, "/channels/"+seg(string(channelID))+"/messages/"+seg(string(messageID))+"/crosspost", nil)
}
