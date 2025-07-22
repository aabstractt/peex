package player

import (
	"github.com/aabstractt/peex"
	"github.com/df-mc/dragonfly/server/player"
)

var (
	quitRegistry = peex.NewRegistry[QuitHandler]()
	joinRegistry = peex.NewRegistry[JoinHandler]()
)

type QuitHandler interface {
	// HandleQuit handles the player quitting the server.
	HandleQuit(*player.Player)
}

type JoinHandler interface {
	// HandleJoin handles the player joining the server.
	HandleJoin(*player.Player)
}

func QuitRegistry() *peex.Registry[QuitHandler] {
	return quitRegistry
}

func JoinRegistry() *peex.Registry[JoinHandler] {
	return joinRegistry
}
