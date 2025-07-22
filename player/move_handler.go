package player

import (
	"github.com/aabstractt/peex"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

var moveRegistry = peex.NewRegistry[MoveHandler]()

type MoveHandler interface {
	// HandleMove handles the movement of a player.
	HandleMove(p *player.Player, ctx *context.MoveContext)
}

func MoveRegistry() *peex.Registry[MoveHandler] {
	return moveRegistry
}
