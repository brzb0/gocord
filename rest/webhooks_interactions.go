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
	return Post[discord.Webhook](ctx, s.c, "/channels/"+string(channelID)+"/webhooks", map[string]string{"name": name})
}

func (s *WebhookService) Get(ctx context.Context, id discord.ID) (*discord.Webhook, error) {
	return Get[discord.Webhook](ctx, s.c, "/webhooks/"+string(id))
}

func (s *WebhookService) ChannelWebhooks(ctx context.Context, channelID discord.ID) ([]discord.Webhook, error) {
	return GetSlice[discord.Webhook](ctx, s.c, "/channels/"+string(channelID)+"/webhooks")
}

func (s *WebhookService) GuildWebhooks(ctx context.Context, guildID discord.ID) ([]discord.Webhook, error) {
	return GetSlice[discord.Webhook](ctx, s.c, "/guilds/"+string(guildID)+"/webhooks")
}

func (s *WebhookService) Delete(ctx context.Context, id discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/webhooks/"+string(id), nil, nil)
}

// InteractionService covers application commands + responses.
type InteractionService struct{ c *Client }

func (c *Client) Interactions() *InteractionService { return &InteractionService{c} }

func (s *InteractionService) GlobalCommands(ctx context.Context, appID discord.ID) ([]discord.ApplicationCommand, error) {
	return GetSlice[discord.ApplicationCommand](ctx, s.c, "/applications/"+string(appID)+"/commands")
}

func (s *InteractionService) CreateGlobalCommand(ctx context.Context, appID discord.ID, cmd discord.ApplicationCommand) (*discord.ApplicationCommand, error) {
	return Post[discord.ApplicationCommand](ctx, s.c, "/applications/"+string(appID)+"/commands", cmd)
}

func (s *InteractionService) OverwriteGlobalCommands(ctx context.Context, appID discord.ID, cmds []discord.ApplicationCommand) ([]discord.ApplicationCommand, error) {
	var out []discord.ApplicationCommand
	if err := s.c.Do(ctx, http.MethodPut, "/applications/"+string(appID)+"/commands", cmds, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *InteractionService) DeleteGlobalCommand(ctx context.Context, appID, cmdID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/applications/"+string(appID)+"/commands/"+string(cmdID), nil, nil)
}

func (s *InteractionService) GuildCommands(ctx context.Context, appID, guildID discord.ID) ([]discord.ApplicationCommand, error) {
	return GetSlice[discord.ApplicationCommand](ctx, s.c, "/applications/"+string(appID)+"/guilds/"+string(guildID)+"/commands")
}

func (s *InteractionService) CreateGuildCommand(ctx context.Context, appID, guildID discord.ID, cmd discord.ApplicationCommand) (*discord.ApplicationCommand, error) {
	return Post[discord.ApplicationCommand](ctx, s.c, "/applications/"+string(appID)+"/guilds/"+string(guildID)+"/commands", cmd)
}

func (s *InteractionService) Respond(ctx context.Context, interactionID discord.ID, token string, resp discord.InteractionResponse) error {
	return s.c.Do(ctx, http.MethodPost, "/interactions/"+string(interactionID)+"/"+url.PathEscape(token)+"/callback", resp, nil)
}

func (s *InteractionService) Followup(ctx context.Context, appID discord.ID, token string, msg discord.FollowupMessage) (*discord.Message, error) {
	return Post[discord.Message](ctx, s.c, "/webhooks/"+string(appID)+"/"+url.PathEscape(token)+"?wait=true", msg)
}

func (s *InteractionService) EditOriginal(ctx context.Context, appID discord.ID, token string, msg discord.FollowupMessage) (*discord.Message, error) {
	var out discord.Message
	if err := s.c.Do(ctx, http.MethodPatch, "/webhooks/"+string(appID)+"/"+url.PathEscape(token)+"/messages/@original", msg, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
