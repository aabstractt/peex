package player

import (
	"github.com/aabstractt/peex"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

var deathRegistry = peex.NewRegistry[DeathHandler]()

type DeathHandler interface {
	// HandleDeath handles the player dying to a particular damage cause.
	HandleDeath(p *player.Player, ctx *context.DeathContext)
}

// DeathRegistry returns the registry for death handlers.
func DeathRegistry() *peex.Registry[DeathHandler] {
	return deathRegistry
}
