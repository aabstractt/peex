package player

import (
	"github.com/aabstractt/peex"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

var blockPlaceRegistry = peex.NewRegistry[BlockPlaceHandler]()

type BlockPlaceHandler interface {
	// HandleBlockPlace is called when a block is placed by a player.
	HandleBlockPlace(p *player.Player, ctx *context.BlockPlaceContext)
}

func BlockPlaceRegistry() *peex.Registry[BlockPlaceHandler] {
	return blockPlaceRegistry
}
