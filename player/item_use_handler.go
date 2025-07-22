package player

import (
	"github.com/aabstractt/peex"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

var itemUseRegistry = peex.NewRegistry[ItemUseHandler]()

type ItemUseHandler interface {
	// HandleItemUse handles the player using an item.
	HandleItemUse(p *player.Player, ctx *context.ItemUseContext)
}

func ItemUseRegistry() *peex.Registry[ItemUseHandler] {
	return itemUseRegistry
}
