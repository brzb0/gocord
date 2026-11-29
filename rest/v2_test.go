package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/brzb0/gocord/discord"
)

func TestPollCreateJSON(t *testing.T) {
	p := discord.PollCreate{Question: "q?", Answers: []discord.PollAnswerIn{{Text: "a"}, {Text: "b", EmojiName: "👍"}}, DurationHours: 24, AllowMultiselect: true}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{`"question":{"text":"q?"}`, `"duration":24`, `"layout_type":1`, `"allow_multiselect":true`, `"emoji":{"name":"👍"}`} {
		if !strings.Contains(s, want) {
			t.Fatalf("falta %s en %s", want, s)
		}
	}
}

func TestCircuitBreaker(t *testing.T) {
	hits := 0
	c, done := mockClient(t, func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"code":0,"message":"401"}`))
	})
	defer done()
	for i := 0; i < 3; i++ {
		if _, err := c.Users().Me(context.Background()); err == nil {
			t.Fatal("se esperaba error 401")
		}
	}
	_, err := c.Users().Me(context.Background())
	if _, ok := err.(*AuthError); !ok {
		t.Fatalf("se esperaba AuthError, got %T (%v)", err, err)
	}
	if hits != 3 {
		t.Fatalf("el 4o request no debe salir (hits=%d)", hits)
	}
}

func TestSendMultipart(t *testing.T) {
	var ctype, payload string
	c, done := mockClient(t, func(w http.ResponseWriter, r *http.Request) {
		ctype = r.Header.Get("Content-Type")
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			t.Errorf("multipart: %v", err)
		}
		payload = r.FormValue("payload_json")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"1","channel_id":"10"}`))
	})
	defer done()
	_, err := c.Messages().Send(context.Background(), "10", SendParams{
		Content: "hi",
		Files:   []File{{Name: "a.txt", ContentType: "text/plain", Data: []byte("x")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(ctype, "multipart/form-data") {
		t.Fatalf("content-type %q", ctype)
	}
	if !strings.Contains(payload, `"content":"hi"`) || !strings.Contains(payload, `"attachments"`) {
		t.Fatalf("payload_json %q", payload)
	}
}

func TestMonetizationList(t *testing.T) {
	var gotURI string
	c, done := mockClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotURI = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[]`))
	})
	defer done()
	if _, err := c.Entitlements().List(context.Background(), "100", EntitlementQuery{Limit: 5}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(gotURI, "/applications/100/entitlements") || !strings.Contains(gotURI, "limit=5") {
		t.Fatalf("uri %q", gotURI)
	}
	if _, err := c.SKUs().List(context.Background(), "100"); err != nil {
		t.Fatal(err)
	}
}
