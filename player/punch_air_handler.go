package player

import (
	"github.com/aabstractt/peex"
	"github.com/df-mc/dragonfly/server/player"
)

var punchAirRegistry = peex.NewRegistry[PunchAirHandler]()

type PunchAirHandler interface {
	// HandlePunchAir is called when a player punches air.
	HandlePunchAir(p *player.Player)
}

func PunchAirRegistry() *peex.Registry[PunchAirHandler] {
	return punchAirRegistry
}
