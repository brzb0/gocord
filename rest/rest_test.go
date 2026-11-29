package rest

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/brzb0/gocord/discord"
)

func mockClient(t *testing.T, h func(w http.ResponseWriter, r *http.Request)) (*Client, func()) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(h))
	old := baseURL
	baseURL = srv.URL
	return New("test-token", true), func() { baseURL = old; srv.Close() }
}

func TestBucketKeyCollapse(t *testing.T) {
	a := bucketKey("DELETE", "/channels/123/messages/456")
	b := bucketKey("DELETE", "/channels/123/messages/789")
	if a != b {
		t.Fatalf("message deletes should share a bucket: %q vs %q", a, b)
	}
	c := bucketKey("GET", "/invites/abc123")
	d := bucketKey("GET", "/invites/xyz999")
	if c != d {
		t.Fatalf("invites should share a bucket: %q vs %q", c, d)
	}
	e := bucketKey("POST", "/webhooks/1/s3cr3t-token")
	f := bucketKey("POST", "/webhooks/1/other-token")
	if e != f {
		t.Fatalf("webhook tokens should share a bucket: %q vs %q", e, f)
	}
	g := bucketKey("GET", "/guilds/1/members/2")
	if g == a {
		t.Fatalf("different resources should not share a bucket")
	}
}

func TestAPIError(t *testing.T) {
	err := parseAPIError(403, []byte(`{"code":50013,"message":"Missing Permissions"}`))
	api, ok := err.(*APIError)
	if !ok {
		t.Fatalf("tipo: %T", err)
	}
	if api.Code != 50013 || api.Status != 403 {
		t.Fatalf("error: %+v", api)
	}
}

func TestMessageHistoryPath(t *testing.T) {
	var gotURI string
	c, done := mockClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotURI = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[{"id":"1","channel_id":"10","content":"hi"}]`))
	})
	defer done()
	msgs, err := c.Messages().History(context.Background(), "10", HistoryQuery{Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(gotURI, "/channels/10/messages") {
		t.Fatalf("path %q", gotURI)
	}
	if !strings.Contains(gotURI, "limit=5") {
		t.Fatalf("query %q", gotURI)
	}
	if len(msgs) != 1 || msgs[0].Content != "hi" {
		t.Fatalf("messages: %+v", msgs)
	}
}

func TestBanBodyAndHeader(t *testing.T) {
	var method, body, reason string
	c, done := mockClient(t, func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		reason = r.Header.Get("X-Audit-Log-Reason")
		w.WriteHeader(http.StatusNoContent)
	})
	defer done()
	if err := c.Guilds().Ban(context.Background(), "1", "2", "spam", 3); err != nil {
		t.Fatal(err)
	}
	if method != http.MethodPut {
		t.Fatalf("method %q", method)
	}
	if !strings.Contains(body, "delete_message_seconds") {
		t.Fatalf("body %q", body)
	}
	if reason != "spam" {
		t.Fatalf("audit reason header %q", reason)
	}
}

func TestSharedScopeStaysPerBucket(t *testing.T) {
	c, done := mockClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Scope", "shared")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"retry_after":0.05,"global":false}`))
	})
	defer done()
	_, err := c.Users().Me(context.Background())
	rl, ok := err.(*RateLimitedError)
	if !ok {
		t.Fatalf("tipo: %T (%v)", err, err)
	}
	if rl.Global || rl.Scope != "shared" {
		t.Fatalf("shared no debe marcar global: %+v", rl)
	}
	if d := c.limiter.waitGlobal(); d > 0 {
		t.Fatal("shared no debe armar backoff global")
	}
}

func TestMsgSegStrict(t *testing.T) {
	if got := msgSeg("123"); got != "123" {
		t.Fatalf("snowflake %q", got)
	}
	if got := msgSeg("@original"); got != "@original" {
		t.Fatalf("@original %q", got)
	}
	if got := msgSeg("1/../../x"); got != "0" {
		t.Fatalf("traversal %q", got)
	}
	if got := msgSeg("a?x=1"); got != "0" {
		t.Fatalf("query smuggle %q", got)
	}
}

func TestFollowupWaits(t *testing.T) {
	var gotURI string
	c, done := mockClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotURI = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"9","channel_id":"10"}`))
	})
	defer done()
	if _, err := c.Interactions().Followup(context.Background(), "100", "tok", discord.FollowupMessage{Content: "x"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotURI, "wait=true") {
		t.Fatalf("followup must use ?wait=true, got %q", gotURI)
	}
}

func TestGlobalHeader429(t *testing.T) {
	c, done := mockClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Scope", "global")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"retry_after":0.05,"global":false}`))
	})
	defer done()
	_, err := c.Users().Me(context.Background())
	rl, ok := err.(*RateLimitedError)
	if !ok {
		t.Fatalf("tipo: %T (%v)", err, err)
	}
	if !rl.Global || rl.Scope != "global" {
		t.Fatalf("429 global por header no detectado: %+v", rl)
	}
	if d := c.limiter.waitGlobal(); d <= 0 {
		t.Fatal("global backoff no armado")
	}
}

func TestGlobalHeaderVariant(t *testing.T) {
	c, done := mockClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Global", "true")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"retry_after":0.05,"global":false}`))
	})
	defer done()
	_, err := c.Users().Me(context.Background())
	rl, ok := err.(*RateLimitedError)
	if !ok {
		t.Fatalf("tipo: %T (%v)", err, err)
	}
	if !rl.Global {
		t.Fatalf("X-RateLimit-Global:true no detectado: %+v", rl)
	}
}

func TestResetEpochFallback(t *testing.T) {
	b := &bucket{}
	b.update(nil, nil, 0, float64(9999999999))
	if d := b.take(); d <= 0 || d > 300*time.Second+time.Second {
		t.Fatalf("epoch Reset deberia imponer espera acotada, got %v", d)
	}
	zero := 0
	b2 := &bucket{limit: 5, remaining: 5}
	b2.update(nil, nil, 0, 0)
	if b2.limit != 5 || b2.remaining != 5 {
		t.Fatal("update sin headers no debe tocar nada")
	}
	b2.update(&zero, &zero, 50, float64(9999999999))
	if b2.remaining != 0 {
		t.Fatal("remaining deberia actualizarse")
	}
	if d := b2.take(); d <= 0 || d > 300*time.Second+time.Second {
		t.Fatalf("Reset-After tiene precedencia y va acotado, got %v", d)
	}
}

func TestSendParamsJSON(t *testing.T) {
	p := SendParams{Content: "hola", Flags: 64}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if m["content"] != "hola" || m["flags"] != float64(64) {
		t.Fatalf("params: %v", m)
	}
}
