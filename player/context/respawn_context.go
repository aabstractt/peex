package context

import (
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

type RespawnContext struct {
	// Position is the position to which the player will respawn.
	dest mgl64.Vec3
	w    *world.World
}

// Destination returns the destination position where the player will respawn.
func (r *RespawnContext) Destination() mgl64.Vec3 {
	return r.dest
}

// SetDestination sets the destination position where the player will respawn.
func (r *RespawnContext) SetDestination(dest mgl64.Vec3) {
	r.dest = dest
}

// World returns the world in which the player will respawn.
func (r *RespawnContext) World() *world.World {
	return r.w
}

// SetWorld sets the world in which the player will respawn.
func (r *RespawnContext) SetWorld(w *world.World) {
	r.w = w
}

// NewRespawnContext creates a new RespawnContext with the given destination position and world.
func NewRespawnContext(dest mgl64.Vec3, w *world.World) *RespawnContext {
	return &RespawnContext{
		dest: dest,
		w:    w,
	}
}
