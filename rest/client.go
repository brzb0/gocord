package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	baseURL    = "https://discord.com/api/v10"
	cdnURL     = "https://cdn.discordapp.com"
	maxRetries = 3
)

// Client is a Discord REST client.
type Client struct {
	http    *http.Client
	token   string
	limiter *limiter
	appID   string
}

// New creates a REST client. Token should be the raw token without prefix;
// pass bot=true for Bot tokens, false for Bearer/OAuth2 tokens.
func New(token string, bot bool) *Client {
	if token != "" && bot && !strings.HasPrefix(token, "Bot ") {
		token = "Bot " + token
	}
	return &Client{
		http:    &http.Client{Timeout: 30 * time.Second},
		token:   token,
		limiter: newLimiter(),
	}
}

// NewWithHTTP allows a custom http.Client (proxy, timeout, etc).
func NewWithHTTP(token string, bot bool, hc *http.Client) *Client {
	c := New(token, bot)
	if hc != nil {
		c.http = hc
	}
	return c
}

func (c *Client) SetApplicationID(id string) { c.appID = id }
func (c *Client) ApplicationID() string      { return c.appID }

func bucketKey(method, path string) string {
	// Collapse major parameters: channel/guild/webhook ids become :id so
	// unrelated resources do not share buckets.
	segs := strings.Split(path, "?")[0]
	parts := strings.Split(segs, "/")
	prev := ""
	for i, p := range parts {
		if p == "" {
			continue
		}
		if prev == "channels" || prev == "guilds" || prev == "webhooks" {
			parts[i] = ":id"
		} else if prev == "members" && p != "search" && p != "me" {
			parts[i] = ":id"
		}
		prev = p
	}
	return method + " " + strings.Join(parts, "/")
}

// Do performs a JSON request and decodes into out (if non-nil).
func (c *Client) Do(ctx context.Context, method, path string, body, out interface{}) error {
	var bodyBytes []byte
	var err error
	if body != nil {
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	key := bucketKey(method, path)
	b := c.limiter.bucketFor(key)
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if d := c.limiter.waitGlobal(); d > 0 {
			if err := sleepCtx(ctx, d); err != nil {
				return err
			}
		}
		if d := b.take(); d > 0 {
			if err := sleepCtx(ctx, d); err != nil {
				return err
			}
		}
		req, err := http.NewRequestWithContext(ctx, method, baseURL+path, bytes.NewReader(bodyBytes))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", c.token)
		req.Header.Set("User-Agent", "gocord (https://github.com/brzb0/gocord, v1)")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return err
		}
		respBody, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		_ = resp.Body.Close()
		h := resp.Header
		if h.Get("X-RateLimit-Bucket") != "" {
			b.update(atoi(h.Get("X-RateLimit-Limit")), atoi(h.Get("X-RateLimit-Remaining")), atof(h.Get("X-RateLimit-Reset-After")))
		}
		switch resp.StatusCode {
		case http.StatusOK, http.StatusCreated, http.StatusNoContent:
			if out != nil && len(respBody) > 0 && resp.StatusCode != http.StatusNoContent {
				if err := json.Unmarshal(respBody, out); err != nil {
					return fmt.Errorf("decode %s %s: %w", method, path, err)
				}
			}
			return nil
		case http.StatusTooManyRequests:
			var rl struct {
				RetryAfter float64 `json:"retry_after"`
				Global     bool    `json:"global"`
			}
			_ = json.Unmarshal(respBody, &rl)
			if rl.RetryAfter <= 0 {
				rl.RetryAfter = atof(h.Get("Retry-After"))
			}
			if rl.RetryAfter <= 0 {
				rl.RetryAfter = 1
			}
			if rl.Global {
				c.limiter.setGlobal(time.Duration(rl.RetryAfter * float64(time.Second)))
			} else {
				b.update(0, 0, rl.RetryAfter)
			}
			if attempt == maxRetries {
				return &RateLimitedError{RetryAfter: rl.RetryAfter, Global: rl.Global}
			}
			continue
		default:
			if resp.StatusCode == 502 || resp.StatusCode == 503 || resp.StatusCode == 504 {
				if attempt < maxRetries {
					_ = sleepCtx(ctx, time.Duration(attempt+1)*300*time.Millisecond)
					continue
				}
			}
			return parseAPIError(resp.StatusCode, respBody)
		}
	}
	return &RateLimitedError{}
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Get/Post/Put/Patch/Delete helpers.
func GetSlice[T any](ctx context.Context, c *Client, path string) ([]T, error) {
	var out []T
	if err := c.Do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func Get[T any](ctx context.Context, c *Client, path string) (*T, error) {
	var out T
	if err := c.Do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func Post[T any](ctx context.Context, c *Client, path string, body interface{}) (*T, error) {
	var out T
	if err := c.Do(ctx, http.MethodPost, path, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
