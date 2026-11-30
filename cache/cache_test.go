package cache

import (
	"testing"

	"github.com/brzb0/gocord/discord"
)

func TestVoiceStates(t *testing.T) {
	c := New()
	c.SyncVoiceStates("1", []discord.VoiceState{
		{UserID: "u1", ChannelID: strptr("10")},
		{UserID: "u2", ChannelID: strptr("10")},
	})
	if got := c.GuildVoiceStates("1"); len(got) != 2 {
		t.Fatalf("snapshot: %d", len(got))
	}
	if _, ok := c.VoiceState("1", "u9"); ok {
		t.Fatal("phantom user")
	}
	// Move u1 to another channel.
	c.StoreVoiceState("1", &discord.VoiceState{UserID: "u1", ChannelID: strptr("11")})
	if vs, ok := c.VoiceState("1", "u1"); !ok || vs.ChannelID == nil || *vs.ChannelID != "11" {
		t.Fatalf("move: %+v", vs)
	}
	// u2 leaves voice entirely.
	c.DeleteVoiceState("1", "u2")
	if got := c.GuildVoiceStates("1"); len(got) != 1 {
		t.Fatalf("leave: %d", len(got))
	}
	// Guild removal clears voice state.
	c.StoreGuild(&discord.Guild{ID: "1"})
	c.RemoveGuild("1")
	if got := c.GuildVoiceStates("1"); len(got) != 0 {
		t.Fatalf("remove guild: %d", len(got))
	}
}

func strptr(s string) *discord.ID {
	id := discord.ID(s)
	return &id
}

func TestMemoryCacheGuildChannel(t *testing.T) {
	c := New()
	g := &discord.Guild{ID: "1", Name: "g"}
	c.StoreGuild(g)
	if _, ok := c.Guild("1"); !ok {
		t.Fatal("guild no guardada")
	}
	ch := &discord.Channel{ID: "10", Type: discord.ChannelTypeGuildText, Name: "general"}
	c.StoreChannel(ch)
	got, ok := c.Channel("10")
	if !ok || got.Name != "general" {
		t.Fatalf("channel: %+v %v", got, ok)
	}
	c.RemoveChannel("10")
	if _, ok := c.Channel("10"); ok {
		t.Fatal("deberia haberse borrado")
	}
}
