package rest

import (
	"context"
	"net/http"
	"net/url"

	"github.com/brzb0/gocord/discord"
)

// WebhookService covers webhook management (bot token).
type WebhookService struct{ c *Client }

func (c *Client) Webhooks() *WebhookService { return &WebhookService{c} }

func (s *WebhookService) Create(ctx context.Context, channelID discord.ID, name string) (*discord.Webhook, error) {
	return Post[discord.Webhook](ctx, s.c, "/channels/"+seg(string(channelID))+"/webhooks", map[string]string{"name": name})
}

func (s *WebhookService) Get(ctx context.Context, id discord.ID) (*discord.Webhook, error) {
	return Get[discord.Webhook](ctx, s.c, "/webhooks/"+seg(string(id)))
}

func (s *WebhookService) ChannelWebhooks(ctx context.Context, channelID discord.ID) ([]discord.Webhook, error) {
	return GetSlice[discord.Webhook](ctx, s.c, "/channels/"+seg(string(channelID))+"/webhooks")
}

func (s *WebhookService) GuildWebhooks(ctx context.Context, guildID discord.ID) ([]discord.Webhook, error) {
	return GetSlice[discord.Webhook](ctx, s.c, "/guilds/"+seg(string(guildID))+"/webhooks")
}

// Message fetches a webhook message by token.
func (s *WebhookService) Message(ctx context.Context, id discord.ID, token, messageID string) (*discord.Message, error) {
	return Get[discord.Message](ctx, s.c, "/webhooks/"+seg(string(id))+"/"+url.PathEscape(token)+"/messages/"+msgSeg(messageID))
}

// EditMessage edits a webhook message by token.
func (s *WebhookService) EditMessage(ctx context.Context, id discord.ID, token, messageID string, msg discord.FollowupMessage) (*discord.Message, error) {
	var out discord.Message
	if err := s.c.Do(ctx, http.MethodPatch, "/webhooks/"+seg(string(id))+"/"+url.PathEscape(token)+"/messages/"+msgSeg(messageID), msg, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteMessage deletes a webhook message by token.
func (s *WebhookService) DeleteMessage(ctx context.Context, id discord.ID, token, messageID string) error {
	return s.c.Do(ctx, http.MethodDelete, "/webhooks/"+seg(string(id))+"/"+url.PathEscape(token)+"/messages/"+msgSeg(messageID), nil, nil)
}

func (s *WebhookService) Delete(ctx context.Context, id discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/webhooks/"+seg(string(id)), nil, nil)
}

// InteractionService covers application commands + responses.
type InteractionService struct{ c *Client }

func (c *Client) Interactions() *InteractionService { return &InteractionService{c} }

func (s *InteractionService) GlobalCommands(ctx context.Context, appID discord.ID) ([]discord.ApplicationCommand, error) {
	return GetSlice[discord.ApplicationCommand](ctx, s.c, "/applications/"+seg(string(appID))+"/commands")
}

func (s *InteractionService) CreateGlobalCommand(ctx context.Context, appID discord.ID, cmd discord.ApplicationCommand) (*discord.ApplicationCommand, error) {
	return Post[discord.ApplicationCommand](ctx, s.c, "/applications/"+seg(string(appID))+"/commands", cmd)
}

func (s *InteractionService) OverwriteGlobalCommands(ctx context.Context, appID discord.ID, cmds []discord.ApplicationCommand) ([]discord.ApplicationCommand, error) {
	var out []discord.ApplicationCommand
	if err := s.c.Do(ctx, http.MethodPut, "/applications/"+seg(string(appID))+"/commands", cmds, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *InteractionService) DeleteGlobalCommand(ctx context.Context, appID, cmdID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/applications/"+seg(string(appID))+"/commands/"+seg(string(cmdID)), nil, nil)
}

func (s *InteractionService) GuildCommands(ctx context.Context, appID, guildID discord.ID) ([]discord.ApplicationCommand, error) {
	return GetSlice[discord.ApplicationCommand](ctx, s.c, "/applications/"+seg(string(appID))+"/guilds/"+seg(string(guildID))+"/commands")
}

func (s *InteractionService) CreateGuildCommand(ctx context.Context, appID, guildID discord.ID, cmd discord.ApplicationCommand) (*discord.ApplicationCommand, error) {
	return Post[discord.ApplicationCommand](ctx, s.c, "/applications/"+seg(string(appID))+"/guilds/"+seg(string(guildID))+"/commands", cmd)
}

func (s *InteractionService) Respond(ctx context.Context, interactionID discord.ID, token string, resp discord.InteractionResponse) error {
	return s.c.Do(ctx, http.MethodPost, "/interactions/"+seg(string(interactionID))+"/"+url.PathEscape(token)+"/callback", resp, nil)
}

func (s *InteractionService) Followup(ctx context.Context, appID discord.ID, token string, msg discord.FollowupMessage) (*discord.Message, error) {
	return Post[discord.Message](ctx, s.c, "/webhooks/"+seg(string(appID))+"/"+url.PathEscape(token)+"?wait=true", msg)
}

// DeleteOriginal deletes the initial interaction response.
func (s *InteractionService) DeleteOriginal(ctx context.Context, appID discord.ID, token string) error {
	return s.c.Do(ctx, http.MethodDelete, "/webhooks/"+seg(string(appID))+"/"+url.PathEscape(token)+"/messages/@original", nil, nil)
}

// EditFollowup edits a followup message.
func (s *InteractionService) EditFollowup(ctx context.Context, appID discord.ID, token, messageID string, msg discord.FollowupMessage) (*discord.Message, error) {
	var out discord.Message
	if err := s.c.Do(ctx, http.MethodPatch, "/webhooks/"+seg(string(appID))+"/"+url.PathEscape(token)+"/messages/"+msgSeg(messageID), msg, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteFollowup deletes a followup message.
func (s *InteractionService) DeleteFollowup(ctx context.Context, appID discord.ID, token, messageID string) error {
	return s.c.Do(ctx, http.MethodDelete, "/webhooks/"+seg(string(appID))+"/"+url.PathEscape(token)+"/messages/"+msgSeg(messageID), nil, nil)
}

func (s *InteractionService) EditOriginal(ctx context.Context, appID discord.ID, token string, msg discord.FollowupMessage) (*discord.Message, error) {
	var out discord.Message
	if err := s.c.Do(ctx, http.MethodPatch, "/webhooks/"+seg(string(appID))+"/"+url.PathEscape(token)+"/messages/@original", msg, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
