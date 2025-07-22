package world

import (
	"github.com/aabstractt/peex"
	"github.com/aabstractt/peex/world/context"
	"github.com/df-mc/dragonfly/server/world"
)

var entitySpawnRegistry = peex.NewRegistry[EntitySpawnHandler]()

type EntitySpawnHandler interface {
	// HandleEntitySpawn handles the spawning of an entity in the world.
	HandleEntitySpawn(tx *world.Tx, ctx *context.EntitySpawnContext)
}

func EntitySpawnRegistry() *peex.Registry[EntitySpawnHandler] {
	return entitySpawnRegistry
}
