package world

import (
	"github.com/aabstractt/peex/world/context"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/world"
)

type handler struct {
	world.NopHandler
}

func Apply(w *world.World) {
	w.Handle(&handler{})
}

func (handler) HandleLeavesDecay(ctx *world.Context, pos cube.Pos) {
	newCtx := context.NewLeavesDecayContext(pos)
	for h := range leavesDecayRegistry.All() {
		h.HandleLeavesDecay(ctx.Val(), newCtx)
	}
}

func (handler) HandleEntitySpawn(tx *world.Tx, e world.Entity) {
	ctx := context.NewEntitySpawnContext(e)

	for h := range entitySpawnRegistry.All() {
		h.HandleEntitySpawn(tx, ctx)
	}
}
