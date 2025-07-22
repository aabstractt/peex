package player

import (
	"github.com/aabstractt/peex"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

var healRegistry = peex.NewRegistry[HealHandler]()

type HealHandler interface {
	// HandleHeal handles the player being healed by a healing source.
	HandleHeal(p *player.Player, ctx *context.HealContext)
}

func HealRegistry() *peex.Registry[HealHandler] {
	return healRegistry
}
