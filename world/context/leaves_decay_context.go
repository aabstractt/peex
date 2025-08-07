package context

import (
	"github.com/aabstractt/peex"
	"github.com/df-mc/dragonfly/server/block/cube"
)

type LeavesDecayContext struct {
	peex.CancellableContext

	// Position is the position of the leaves block that is decaying.
	pos cube.Pos
}

func NewLeavesDecayContext(pos cube.Pos) *LeavesDecayContext {
	return &LeavesDecayContext{pos: pos}
}

// Pos returns the position of the leaves block that is decaying.
func (l *LeavesDecayContext) Pos() cube.Pos {
	return l.pos
}
