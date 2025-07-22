package world

import (
	"github.com/aabstractt/peex/world/context"
	"github.com/df-mc/dragonfly/server/world"
)

type handler struct {
	world.NopHandler
}

func Apply(w *world.World) {
	w.Handle(&handler{})
}

func (handler) HandleEntitySpawn(tx *world.Tx, e world.Entity) {
	ctx := context.NewEntitySpawnContext(e)

	for h := range entitySpawnRegistry.All() {
		h.HandleEntitySpawn(tx, ctx)
	}
}
