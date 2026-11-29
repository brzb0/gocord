package gocord

import (
	"context"
	"testing"

	"github.com/brzb0/gocord/builders"
	"github.com/brzb0/gocord/discord"
	"github.com/brzb0/gocord/gateway"
)

func TestSnowflakeTime(t *testing.T) {
	id := discord.ID("175928847299117063")
	ts, err := id.Time()
	if err != nil || ts.IsZero() {
		t.Fatalf("snowflake time: %v", err)
	}
}

func TestMessageBuilder(t *testing.T) {
	p := builders.NewMessage().Content("hi").Ephemeral().Build()
	if p.Content != "hi" || p.Flags != 64 {
		t.Fatalf("builder flags: %+v", p)
	}
	e := builders.NewEmbed().Title("t").Description("d").Build()
	if e.Title != "t" || e.Description != "d" {
		t.Fatalf("embed: %+v", e)
	}
}

func TestOnRegistersKnownEvents(t *testing.T) {
	c, err := New("TOKEN")
	if err != nil {
		t.Fatal(err)
	}
	nop := func(ctx context.Context, e *gateway.MessageCreate) error { return nil }
	// These must not panic, including types that were missing registration.
	On[gateway.MessageCreate](c, nop)
	On[gateway.GuildMemberUpdate](c, func(ctx context.Context, e *gateway.GuildMemberUpdate) error { return nil })
	On[gateway.GuildRoleCreate](c, func(ctx context.Context, e *gateway.GuildRoleCreate) error { return nil })
	On[gateway.GuildRoleUpdate](c, func(ctx context.Context, e *gateway.GuildRoleUpdate) error { return nil })
	On[gateway.GuildRoleDelete](c, func(ctx context.Context, e *gateway.GuildRoleDelete) error { return nil })
	On[gateway.AutoModRuleCreate](c, func(ctx context.Context, e *gateway.AutoModRuleCreate) error { return nil })
	On[gateway.ScheduledEventCreate](c, func(ctx context.Context, e *gateway.ScheduledEventCreate) error { return nil })
}

func TestOnPanicsForUnknownEvents(t *testing.T) {
	c, _ := New("TOKEN")
	type nope struct{ X int }
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for unregistered event type")
		}
	}()
	On[nope](c, func(ctx context.Context, e *nope) error { return nil })
}

// Real dispatch behavior is covered by gateway/dispatcher_test.go.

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
