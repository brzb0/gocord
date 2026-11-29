package main

import (
	"context"
	"log"
	"os"

	"github.com/brzb0/gocord"
	"github.com/brzb0/gocord/builders"
	"github.com/brzb0/gocord/discord"
)

func main() {
	token := os.Getenv("DISCORD_TOKEN")
	appID := discord.ID(os.Getenv("DISCORD_APP_ID"))
	guildID := discord.ID(os.Getenv("DISCORD_GUILD_ID"))
	if token == "" || appID == "" {
		log.Fatal("DISCORD_TOKEN y DISCORD_APP_ID son requeridos")
	}
	c, _ := gocord.New(token)
	ctx := context.Background()
	cmd := builders.NewCommand("ping", "Responde pong").Build()
	if guildID != "" {
		created, err := c.Interactions().CreateGuildCommand(ctx, appID, guildID, cmd)
		if err != nil {
			log.Fatal(err)
		}
		log.Println("comando creado:", created.ID, created.Name)
		return
	}
	created, err := c.Interactions().CreateGlobalCommand(ctx, appID, cmd)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("comando global creado:", created.ID)
}
