package player

import (
	"github.com/aabstractt/peex"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

var chatRegistry = peex.NewRegistry[ChatHandler]()

type ChatHandler interface {
	// HandleChat handles a message sent in the chat by a player.
	// If the message should be cancelled, return true.
	// cancelled is true if the already was cancelled by another handler.
	HandleChat(p *player.Player, ctx *context.ChatContext)
}

// ChatRegistry returns the registry for chat handlers.
func ChatRegistry() *peex.Registry[ChatHandler] {
	return chatRegistry
}
