package player

import (
	"github.com/aabstractt/peex"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

var respawnRegistry = peex.NewRegistry[RespawnHandler]()

type RespawnHandler interface {
	// HandleRespawn handles the player respawning in a world. The context contains the destination position and world.
	HandleRespawn(p *player.Player, ctx *context.RespawnContext)
}

func RespawnRegistry() *peex.Registry[RespawnHandler] {
	return respawnRegistry
}
