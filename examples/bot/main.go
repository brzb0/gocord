package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/brzb0/gocord"
	"github.com/brzb0/gocord/builders"
	"github.com/brzb0/gocord/discord"
	"github.com/brzb0/gocord/gateway"
	"github.com/brzb0/gocord/rest"
)

func main() {
	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		log.Fatal("DISCORD_TOKEN is required")
	}
	c, err := gocord.New(token,
		gocord.WithIntents(discord.IntentGuilds|discord.IntentGuildMessages|discord.IntentMessageContent|discord.IntentGuildMembers),
	)
	if err != nil {
		log.Fatal(err)
	}
	gocord.On[gateway.MessageCreate](c, func(ctx context.Context, m *gateway.MessageCreate) error {
		if m.Author.Bot {
			return nil
		}
		if m.Content == "!ping" {
			_, err := c.Messages().Send(ctx, m.ChannelID, builders.NewMessage().Content("pong").Build())
			return err
		}
		if m.Content == "!embed" {
			e := builders.NewEmbed().Title("gocord").Description("libreria usable").Color(0x5865F2).Build()
			_, err := c.Messages().Send(ctx, m.ChannelID, builders.NewMessage().Content("demo").AddEmbed(e).Build())
			return err
		}
		if m.Content == "!poll" {
			_, err := c.Messages().Send(ctx, m.ChannelID, builders.NewMessage().
				AddComponentRow(builders.Button(discord.ButtonPrimary, "votar", "vote-btn")).
				Build())
			return err
		}
		if m.Content == "!v2" {
			_, err := c.Messages().Send(ctx, m.ChannelID, rest.SendParams{
				Flags: builders.ComponentsV2Flag,
				Components: []discord.Component{
					builders.Container(nil, builders.TextDisplay("# Hola desde V2"), builders.Separator(true, 1)),
				},
			})
			return err
		}
		return nil
	})
	gocord.On[gateway.InteractionCreate](c, func(ctx context.Context, in *gateway.InteractionCreate) error {
		i := discord.Interaction(in.Interaction)
		if i.Type != discord.InteractionApplicationCommand {
			return nil
		}
		return c.Interactions().Respond(ctx, i.ID, i.Token, discord.InteractionResponse{
			Type: discord.CallbackChannelMessageWithSource,
			Data: &discord.InteractionCallbackData{Content: "hola desde gocord"},
		})
	})
	_ = rest.SendParams{}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	log.Println("gocord bot running")
	if err := c.Run(ctx); err != nil {
		log.Println("exit:", err)
	}
}
