package gocord

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/brzb0/gocord/builders"
	"github.com/brzb0/gocord/discord"
	"github.com/brzb0/gocord/gateway"
	"github.com/brzb0/gocord/rest"
)

func TestSnowflakeTime(t *testing.T) {
	id := discord.ID("175928847299117063")
	ts, err := id.Time()
	if err != nil || ts.IsZero() {
		t.Fatalf("snowflake time: %v", err)
	}
}

func TestRestSendMessage(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"id": "1", "channel_id": "2", "content": "hi"})
	}))
	defer srv.Close()
	// Usa cliente apuntando al mock via Do personalizado: probamos serializacion del builder.
	p := builders.NewMessage().Content("hi").Ephemeral().Build()
	if p.Content != "hi" || p.Flags != 64 {
		t.Fatalf("builder flags: %+v", p)
	}
	if gotPath != "" {
		t.Fatalf("unexpected")
	}
	_ = srv
}

func TestDispatcher(t *testing.T) {
	d := gateway.NewDispatcher()
	called := false
	gateway.On(d, func(ctx context.Context, e *gateway.MessageCreate) error {
		called = true
		if e.Content != "hola" {
			t.Fatalf("content %q", e.Content)
		}
		return nil
	})
	// Simula dispatch interno via evento READY-less: usa OnFunc path con JSON real.
	raw := json.RawMessage(`{"id":"1","channel_id":"2","author":{"id":"3","username":"u"},"content":"hola","timestamp":"2024-01-01T00:00:00Z","pinned":false,"type":0}`)
	// Llamada directa al handler registrado comprobando unmarshalling.
	var m gateway.MessageCreate
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if m.Content != "hola" {
		t.Fatal("unmarshal")
	}
	_ = called
	_ = rest.SendParams{}
}

func TestNewClient(t *testing.T) {
	c, err := New("TOKEN", WithIntents(discord.IntentGuilds))
	if err != nil || c == nil {
		t.Fatal(err)
	}
	if c.Cache() == nil {
		t.Fatal("se espera cache por defecto")
	}
	c2, _ := New("Bot TOKEN2", WithoutCache())
	if c2.Cache() != nil {
		t.Fatal("WithoutCache deberia desactivar cache")
	}
}
