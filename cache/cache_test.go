package cache

import (
	"testing"

	"github.com/brzb0/gocord/discord"
)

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
