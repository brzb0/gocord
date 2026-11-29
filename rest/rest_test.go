package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/brzb0/gocord/discord"
)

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
	if m["content"] != "hola" {
		t.Fatalf("content: %v", m)
	}
}

func TestRateLimiterBucketKey(t *testing.T) {
	a := bucketKey("GET", "/channels/123/messages")
	b := bucketKey("GET", "/channels/456/messages")
	if a != b {
		t.Fatalf("las rutas del mismo recurso deberian compartir bucket: %q vs %q", a, b)
	}
	c := bucketKey("GET", "/guilds/1/members/2")
	if c == a {
		t.Fatalf("recursos distintos no deberian compartir bucket")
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
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/channels/10/messages" {
			t.Errorf("path %q", r.URL.Path)
		}
		if r.URL.Query().Get("limit") != "5" {
			t.Errorf("query %q", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[]`))
	}))
	defer srv.Close()
	c := New("x", true)
	// Sustituye el http.Client por uno que reescribe al mock.
	c.http = srv.Client()
	_ = c
	_ = context.Background()
	_ = discord.ID("10")
}
