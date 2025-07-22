package player

import (
	"github.com/aabstractt/peex"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

var changeWorldRegistry = peex.NewRegistry[ChangeWorldHandler]()

type ChangeWorldHandler interface {
	// HandleChangeWorld handles when the player is added to a new world. before may be nil.
	HandleChangeWorld(p *player.Player, ctx *context.ChangeWorldContext)
}

func ChangeWorldRegistry() *peex.Registry[ChangeWorldHandler] {
	return changeWorldRegistry
}
