package command

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
	"github.com/disgoorg/disgo/rest"
)

// privateReplies marks every new reply as ephemeral, so only the user who ran
// the command sees it. Message updates keep the visibility of the original.
func privateReplies(next handler.Handler) handler.Handler {
	return func(e *handler.InteractionEvent) error {
		respond := e.Respond
		e.Respond = func(t discord.InteractionResponseType, data discord.InteractionResponseData, opts ...rest.RequestOpt) error {
			return respond(t, ephemeral(t, data), opts...)
		}
		return next(e)
	}
}

func ephemeral(t discord.InteractionResponseType, data discord.InteractionResponseData) discord.InteractionResponseData {
	if t != discord.InteractionResponseTypeCreateMessage && t != discord.InteractionResponseTypeDeferredCreateMessage {
		return data
	}
	// data is nil for a public deferred reply
	message, _ := data.(discord.MessageCreate)
	message.Flags = message.Flags.Add(discord.MessageFlagEphemeral)
	return message
}
