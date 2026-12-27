package command

import (
	"encoding/json"
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/handler"
	"github.com/disgoorg/disgo/rest"
)

func TestPrivateReplies(t *testing.T) {
	const raw = `{"id":"1","application_id":"2","type":2,"token":"t","version":1,"guild_id":"3",
		"channel":{"id":"4","type":0},"member":{"user":{"id":"5","username":"u"},"roles":[]},
		"data":{"id":"6","name":"x","type":1}}`
	interaction, err := discord.UnmarshalInteraction([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(e *handler.CommandEvent) error{
		"create":           func(e *handler.CommandEvent) error { return e.CreateMessage(discord.MessageCreate{Content: "a"}) },
		"public deferred":  func(e *handler.CommandEvent) error { return e.DeferCreateMessage(false) },
		"private deferred": func(e *handler.CommandEvent) error { return e.DeferCreateMessage(true) },
		"other flags kept": func(e *handler.CommandEvent) error {
			return e.CreateMessage(discord.MessageCreate{Flags: discord.MessageFlagSuppressEmbeds})
		},
	}
	for name, run := range cases {
		t.Run(name, func(t *testing.T) {
			var got discord.MessageCreate
			r := handler.New()
			r.Use(privateReplies)
			r.SlashCommand("/x", func(_ discord.SlashCommandInteractionData, e *handler.CommandEvent) error { return run(e) })
			r.OnEvent(&events.InteractionCreate{
				GenericEvent: events.NewGenericEvent(nil, 0, 0),
				Interaction:  interaction,
				Respond: func(_ discord.InteractionResponseType, data discord.InteractionResponseData, _ ...rest.RequestOpt) error {
					b, err := json.Marshal(data)
					if err != nil {
						return err
					}
					got, _ = data.(discord.MessageCreate)
					t.Log(string(b))
					return nil
				},
			})
			if !got.Flags.Has(discord.MessageFlagEphemeral) {
				t.Fatalf("reply is public: %+v", got)
			}
			if name == "other flags kept" && !got.Flags.Has(discord.MessageFlagSuppressEmbeds) {
				t.Fatal("lost existing flag")
			}
		})
	}
}
