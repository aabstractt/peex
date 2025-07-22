package player

import (
	"github.com/aabstractt/peex"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

var hurtRegistry = peex.NewRegistry[HurtHandler]()

type HurtHandler interface {
	// HandleHurt handles the player being hurt by any damage source.
	HandleHurt(p *player.Player, ctx *context.HurtContext)
}

func HurtRegistry() *peex.Registry[HurtHandler] {
	return hurtRegistry
}
