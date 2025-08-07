package world

import (
	"github.com/aabstractt/peex"
	"github.com/aabstractt/peex/world/context"
	"github.com/df-mc/dragonfly/server/world"
)

var leavesDecayRegistry = peex.NewRegistry[LeavesDecayHandler]()

type LeavesDecayHandler interface {
	// HandleLeavesDecay handles the decay of leaves blocks in the world.
	HandleLeavesDecay(tx *world.Tx, ctx *context.LeavesDecayContext)
}

func LeavesDecayRegistry() *peex.Registry[LeavesDecayHandler] {
	return leavesDecayRegistry
}
