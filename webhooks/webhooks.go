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

// ExecuteOptions carries the optional Execute query params.
// ThreadID is required when the webhook channel is a forum or media
// channel (a thread is used or created instead of posting to the channel).
type ExecuteOptions struct {
	ThreadID       string
	WithComponents bool
}

func (c *Client) Execute(ctx context.Context, msg discord.FollowupMessage, username, avatarURL string) (*discord.Message, error) {
	return c.ExecuteWith(ctx, msg, username, avatarURL, ExecuteOptions{})
}

func isSnowflake(s string) bool {
	if s == "" || len(s) > 24 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func (c *Client) ExecuteWith(ctx context.Context, msg discord.FollowupMessage, username, avatarURL string, opt ExecuteOptions) (*discord.Message, error) {
	if opt.ThreadID != "" && !isSnowflake(opt.ThreadID) {
		return nil, fmt.Errorf("webhook execute: invalid thread_id")
	}
	body := map[string]interface{}{}
	if msg.Content != "" {
		body["content"] = msg.Content
	}
	if msg.Embeds != nil {
		body["embeds"] = msg.Embeds
	}
	if msg.Flags != 0 {
		body["flags"] = msg.Flags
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
	q := url.Values{"wait": []string{"true"}}
	if opt.ThreadID != "" {
		q.Set("thread_id", opt.ThreadID)
	}
	if opt.WithComponents {
		q.Set("with_components", "true")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+"?"+q.Encode(), bytes.NewReader(b))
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
