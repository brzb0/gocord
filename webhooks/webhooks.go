package webhooks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/brzb0/gocord/discord"
)

// Client sends messages through a webhook URL/token without a bot token.
type Client struct {
	http  *http.Client
	id    string
	token string
}

func New(id, token string) *Client {
	return &Client{http: &http.Client{Timeout: 15 * time.Second}, id: id, token: token}
}

func (c *Client) base() string {
	return "https://discord.com/api/v10/webhooks/" + url.PathEscape(c.id) + "/" + url.PathEscape(c.token)
}

func (c *Client) Execute(ctx context.Context, msg discord.FollowupMessage, username, avatarURL string) (*discord.Message, error) {
	body := map[string]interface{}{
		"content": msg.Content,
		"embeds":  msg.Embeds,
		"flags":   msg.Flags,
	}
	if username != "" {
		body["username"] = username
	}
	if avatarURL != "" {
		body["avatar_url"] = avatarURL
	}
	if msg.AllowedMentions != nil {
		body["allowed_mentions"] = msg.AllowedMentions
	}
	if len(msg.Components) > 0 {
		body["components"] = msg.Components
	}
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+"?wait=true", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		// Never include the request URL: it embeds the webhook token.
		return nil, fmt.Errorf("webhook execute: transport error")
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode >= 300 {
		if len(raw) > 2048 {
			raw = raw[:2048]
		}
		return nil, fmt.Errorf("webhook execute: %s: %s", resp.Status, string(raw))
	}
	var out discord.Message
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
