package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"
)

const maxRetries = 3

// baseURL is a var (not const) so tests can point the client at a mock.
var baseURL = "https://discord.com/api/v10"

// defaultTransport keeps idle connections alive so bursty bots
// reuse TCP/TLS instead of redialing (default MaxIdleConnsPerHost=2).
func defaultTransport() *http.Transport {
	return &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
	}
}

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
		http:    &http.Client{Timeout: 30 * time.Second, Transport: defaultTransport()},
		token:   token,
		limiter: newLimiter(),
	}
}

// NewWithHTTP allows a custom http.Client (proxy, timeout, etc).
// The client must use verified TLS; a zero Timeout is replaced with 30s.
func NewWithHTTP(token string, bot bool, hc *http.Client) *Client {
	c := New(token, bot)
	if hc != nil {
		if hc.Timeout == 0 {
			clone := *hc
			clone.Timeout = 30 * time.Second
			hc = &clone
		}
		c.http = hc
	}
	return c
}

func (c *Client) SetApplicationID(id string) { c.appID = id }
func (c *Client) ApplicationID() string      { return c.appID }

// seg escapes one path segment. Numeric snowflakes and @me pass through;
// anything else is PathEscaped so tainted input cannot change the route.
func seg(s string) string {
	if s == "@me" || isSnowflake(s) {
		return s
	}
	return url.PathEscape(s)
}

func isSnowflake(s string) bool {
	if len(s) < 1 || len(s) > 24 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func bucketKey(method, path string) string {
	// Collapse IDs, invite codes, webhook/interaction tokens and reaction
	// emojis so high-cardinality routes share one bucket instead of one
	// per ID. Single-pass scan, no Split/Join allocations.
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	var b strings.Builder
	b.Grow(len(path) + len(method) + 1)
	b.WriteString(method)
	prev, pprev := "", ""
	rest := path
	for len(rest) > 0 {
		if rest[0] == '/' {
			rest = rest[1:]
			continue
		}
		seg := rest
		if i := strings.IndexByte(rest, '/'); i >= 0 {
			seg, rest = rest[:i], rest[i+1:]
		} else {
			rest = ""
		}
		b.WriteByte('/')
		switch {
		case isSnowflake(seg):
			b.WriteString(":id")
			seg = ":id"
		case prev == "invites":
			b.WriteString(":code")
			seg = ":code"
		case prev == ":id" && (pprev == "webhooks" || pprev == "interactions"):
			b.WriteString(":token")
			seg = ":token"
		case prev == "reactions":
			b.WriteString(":emoji")
			seg = ":emoji"
		case prev == "members" && seg != "search" && seg != "@me" && seg != "me":
			b.WriteString(":id")
			seg = ":id"
		default:
			b.WriteString(seg)
		}
		pprev, prev = prev, seg
	}
	return b.String()
}

// sanitizeURLError strips credential-equivalent URL segments from
// transport errors (*url.Error embeds the full request URL, which for
// webhook/interaction routes contains the secret token).
func sanitizeURLError(err error) error {
	var uerr *url.Error
	if !errors.As(err, &uerr) {
		return err
	}
	sanitized := *uerr
	sanitized.URL = redactPath(uerr.URL)
	return &sanitized
}

// sanitizeReason strips CR/LF (rejected opaquely by the transport)
// and enforces Discord’s 512-char audit-log reason limit.
func sanitizeReason(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > 512 {
		s = s[:512]
	}
	return s
}

// msgSeg allows snowflake IDs and the @original pseudo-ID used by
// webhook routes. Anything else becomes "0" (Discord 404s it) so
// tainted input cannot change the route or smuggle query strings.
func msgSeg(s string) string {
	if s == "@original" || isSnowflake(s) {
		return s
	}
	return "0"
}

// redactPath replaces credential-equivalent segments (webhook and
// interaction tokens) so they never leak into error messages or logs.
func redactPath(path string) string {
	segs := strings.Split(path, "/")
	for i := 0; i < len(segs); i++ {
		if (segs[i] == "webhooks" || segs[i] == "interactions") && i+2 < len(segs) {
			segs[i+2] = "REDACTED"
		}
	}
	return strings.Join(segs, "/")
}

// Do performs a JSON request and decodes into out (if non-nil).
func (c *Client) Do(ctx context.Context, method, path string, body, out interface{}) error {
	return c.DoWithHeaders(ctx, method, path, body, out, nil)
}

// DoWithHeaders is Do with extra headers (e.g. X-Audit-Log-Reason).
// Callers must not override Authorization/Content-Type/User-Agent here;
// authentication is owned by the Client.
func (c *Client) DoWithHeaders(ctx context.Context, method, path string, body, out interface{}, headers map[string]string) error {
	var bodyBytes []byte
	var err error
	if body != nil {
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	return c.doRaw(ctx, method, path, bodyBytes, body != nil, "application/json", out, headers)
}

// File is an upload for multipart requests (message attachments,
// sticker images). Data is held in memory; keep uploads small.
// Name is sanitized (no path separators, quotes or newlines) and the
// number and size of files are capped (10 files, 25 MiB each).
type File struct {
	Name        string
	ContentType string
	Data        []byte
}

const (
	maxUploadFiles = 10
	maxUploadBytes = 25 << 20
)

func sanitizeFilename(name string) string {
	name = strings.ReplaceAll(name, "\x00", "")
	if i := strings.LastIndexAny(name, "/\\"); i >= 0 {
		name = name[i+1:]
	}
	name = strings.Map(func(r rune) rune {
		switch r {
		case '"', ';', '\r', '\n':
			return '_'
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		name = "file"
	}
	return name
}

func sanitizeContentType(ct string) string {
	if i := strings.IndexByte(ct, ';'); i >= 0 {
		ct = ct[:i]
	}
	ct = strings.TrimSpace(ct)
	if ct == "" || strings.ContainsAny(ct, "\r\n") {
		return "application/octet-stream"
	}
	return ct
}

// DoMultipartForm sends discrete form fields plus files under fileField.
// Used by endpoints that do not take payload_json (e.g. sticker create).
func (c *Client) DoMultipartForm(ctx context.Context, method, path string, fields map[string]string, fileField string, files []File, out interface{}, headers map[string]string) error {
	if len(files) > maxUploadFiles {
		return fmt.Errorf("multipart: too many files (%d, max %d)", len(files), maxUploadFiles)
	}
	var total int
	for _, f := range files {
		total += len(f.Data)
	}
	if total > maxUploadBytes {
		return fmt.Errorf("multipart: total upload too large (%d bytes, max %d)", total, maxUploadBytes)
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := w.WriteField(k, v); err != nil {
			return err
		}
	}
	for _, f := range files {
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, sanitizeFilename(fileField), sanitizeFilename(f.Name)))
		h.Set("Content-Type", sanitizeContentType(f.ContentType))
		fw, err := w.CreatePart(h)
		if err != nil {
			return err
		}
		if _, err := fw.Write(f.Data); err != nil {
			return err
		}
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.doRaw(ctx, method, path, buf.Bytes(), true, w.FormDataContentType(), out, headers)
}

// DoMultipart sends payload as the payload_json part plus files[0..n].
// Use it for endpoints that require multipart/form-data.
func (c *Client) DoMultipart(ctx context.Context, method, path string, payload interface{}, files []File, out interface{}, headers map[string]string) error {
	if len(files) > maxUploadFiles {
		return fmt.Errorf("multipart: too many files (%d, max %d)", len(files), maxUploadFiles)
	}
	var total int
	for _, f := range files {
		total += len(f.Data)
	}
	if total > maxUploadBytes {
		return fmt.Errorf("multipart: total upload too large (%d bytes, max %d)", total, maxUploadBytes)
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if payload != nil {
		pj, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		fw, err := w.CreateFormField("payload_json")
		if err != nil {
			return err
		}
		if _, err := fw.Write(pj); err != nil {
			return err
		}
	}
	for i, f := range files {
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="files[%d]"; filename="%s"`, i, sanitizeFilename(f.Name)))
		h.Set("Content-Type", sanitizeContentType(f.ContentType))
		fw, err := w.CreatePart(h)
		if err != nil {
			return err
		}
		if _, err := fw.Write(f.Data); err != nil {
			return err
		}
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.doRaw(ctx, method, path, buf.Bytes(), true, w.FormDataContentType(), out, headers)
}

func (c *Client) doRaw(ctx context.Context, method, path string, bodyBytes []byte, hasBody bool, contentType string, out interface{}, headers map[string]string) error {
	key := bucketKey(method, path)
	if c.limiter.authBlocked(key) {
		return &AuthError{Failures: 3, Route: key}
	}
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
			// Paths are pre-escaped, but never leak a raw URL just in case.
			return sanitizeURLError(err)
		}
		req.Header.Set("Authorization", c.token)
		req.Header.Set("User-Agent", "gocord (https://github.com/brzb0/gocord, v1)")
		for k, v := range headers {
			// Authentication and framing headers are owned by the
			// client; callers cannot override them here.
			switch strings.ToLower(k) {
			case "authorization", "content-type", "user-agent":
				continue
			}
			req.Header.Set(k, v)
		}
		if hasBody {
			req.Header.Set("Content-Type", contentType)
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return sanitizeURLError(err)
		}
		respBody, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		if err != nil {
			_ = resp.Body.Close()
			return fmt.Errorf("read %s %s: %w", method, redactPath(path), err)
		}
		// Drain small remainders so the connection can be reused.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		_ = resp.Body.Close()
		h := resp.Header
		if h.Get("X-RateLimit-Bucket") != "" {
			var lp, rp *int
			if s := h.Get("X-RateLimit-Limit"); s != "" {
				v := atoi(s)
				lp = &v
			}
			if s := h.Get("X-RateLimit-Remaining"); s != "" {
				v := atoi(s)
				rp = &v
			}
			b.update(lp, rp, atof(h.Get("X-RateLimit-Reset-After")), atof(h.Get("X-RateLimit-Reset")))
		}
		switch resp.StatusCode {
		case http.StatusOK, http.StatusCreated, http.StatusNoContent:
			c.limiter.authOK(key)
			if out != nil && len(respBody) > 0 && resp.StatusCode != http.StatusNoContent {
				if err := json.Unmarshal(respBody, out); err != nil {
					return fmt.Errorf("decode %s %s: %w", method, redactPath(path), err)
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
			// Clamp: a corrupt/huge Retry-After must not overflow the
			// sleep conversion (fail-closed instead of hot-looping).
			if rl.RetryAfter > 300 {
				rl.RetryAfter = 300
			}
			// The body flag is not the only global signal: Discord also
			// sends X-RateLimit-Global and X-RateLimit-Scope: global.
			// Match case-insensitively: a missed true-global would fail
			// open into per-bucket retries and risk a Cloudflare ban.
			isGlobal := rl.Global ||
				strings.EqualFold(strings.TrimSpace(h.Get("X-RateLimit-Global")), "true") ||
				strings.EqualFold(strings.TrimSpace(h.Get("X-RateLimit-Scope")), "global")
			scope := strings.TrimSpace(h.Get("X-RateLimit-Scope"))
			switch scope {
			case "user", "global", "shared":
			default:
				scope = ""
			}
			if isGlobal {
				c.limiter.setGlobal(time.Duration(rl.RetryAfter * float64(time.Second)))
			} else {
				zero := 0
				b.update(&zero, &zero, rl.RetryAfter, 0)
			}
			if attempt == maxRetries {
				return &RateLimitedError{RetryAfter: rl.RetryAfter, Global: isGlobal, Scope: scope}
			}
			continue
		default:
			if resp.StatusCode == 502 || resp.StatusCode == 503 || resp.StatusCode == 504 {
				if attempt < maxRetries {
					d := time.Duration(attempt+1) * 300 * time.Millisecond
					if ra := atof(h.Get("Retry-After")); ra > 0 {
						if ra > 300 {
							ra = 300
						}
						d = time.Duration(ra * float64(time.Second))
					}
					if err := sleepCtx(ctx, d); err != nil {
						return err
					}
					continue
				}
			}
			if resp.StatusCode == http.StatusUnauthorized {
				c.limiter.authFailed(key)
				return parseAPIError(resp.StatusCode, respBody)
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
