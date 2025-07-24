package player

import (
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
	"log/slog"
	"time"
)

var srv *server.Server

type Handler struct {
	player.NopHandler
}

// Inject applies the handler to a player. This should be called to apply the handler to a player.
func Inject(s *server.Server, p *player.Player) {
	srv = s

	defer func() {
		err := recover()
		if err == nil {
			return
		}

		p.Disconnect("<red>An error occurred while joining the game. Please try again later.</red>")
		slog.Error("[Player - %s] Error applying participant handler: %v", p.Name(), err)
	}()

	p.Handle(Handler{})

	for h := range joinRegistry.All() {
		h.HandleJoin(p)
	}
}

// HandleBlockBreak handles a block that is being broken by a player. ctx.Cancel() may be called to cancel
// the block being broken. A pointer to a slice of the block's drops is passed, and may be altered
// to change what items will actually be dropped.
func (Handler) HandleBlockBreak(ectx *player.Context, pos cube.Pos, drops *[]item.Stack, xp *int) {
	ctx := context.NewBlockBreakContext(pos, *drops, *xp)

	for h := range blockBreakRegistry.All() {
		h.BlockBreak(ectx.Val(), ctx)
	}

	*drops = ctx.Drops()
	*xp = ctx.XP()

	if ctx.Cancelled() {
		ectx.Cancel()
	}
}

// HandleBlockPlace handles the player placing a specific block at a position in its world. ctx.Cancel()
// may be called to cancel the block being placed.
func (Handler) HandleBlockPlace(ectx *player.Context, pos cube.Pos, b world.Block) {
	ctx := context.NewBlockPlaceContext(pos, b)

	for h := range blockPlaceRegistry.All() {
		h.HandleBlockPlace(ectx.Val(), ctx)
	}

	if ctx.Cancelled() {
		ectx.Cancel()
	}
}

func (Handler) HandleAttackEntity(ectx *player.Context, e world.Entity, force, height *float64, critical *bool) {
	ctx := context.NewAttackEntityContext(e, *force, *height, *critical)

	for h := range attackEntityRegistry.All() {
		h.HandleAttackEntity(ectx.Val(), ctx)
	}

	*force = ctx.Force()
	*height = ctx.Height()
	*critical = ctx.Critical()

	if ctx.Cancelled() {
		ectx.Cancel()
	}
}

// HandleHurt handles the player being hurt by a damage source. ctx.Cancel() may be called to cancel the
// damage being dealt to the player. The damage dealt to the player may be changed by assigning to *damage.
func (Handler) HandleHurt(ectx *player.Context, damage *float64, immune bool, attackImmunity *time.Duration, src world.DamageSource) {
	ctx := context.NewHurtContext(*damage, immune, *attackImmunity, src)

	for h := range hurtRegistry.All() {
		h.HandleHurt(ectx.Val(), ctx)
	}

	*damage = ctx.Damage()
	*attackImmunity = ctx.AttackImmunity()

	if ctx.Cancelled() {
		ectx.Cancel()
	}
}

// HandleDeath handles the player dying to a particular damage cause.
func (Handler) HandleDeath(p *player.Player, src world.DamageSource, keepInv *bool) {
	slog.Info("[Player Someone died", "player", p.Name())

	ctx := context.NewDeathContext(src, *keepInv)
	ctx.SetKiller(context.AttackerFromSource(src))

	ctx.SetMessageCondition(func(p *player.Player) bool {
		return true
	})

	for h := range deathRegistry.All() {
		h.HandleDeath(p, ctx)
	}

	*keepInv = ctx.KeepInventory()

	msg := ctx.Message()
	if msg == "" {
		return
	}

	msgCondition := ctx.MessageCondition()
	if msgCondition == nil {
		panic("player: death message condition cannot be nil")
	}

	for t := range srv.Players(p.Tx()) {
		if !msgCondition(t) {
			continue
		}

		t.Message(msg)
	}
}

func (Handler) HandleRespawn(p *player.Player, destination *mgl64.Vec3, w **world.World) {
	ctx := context.NewRespawnContext(*destination, *w)

	for h := range respawnRegistry.All() {
		h.HandleRespawn(p, ctx)
	}

	*destination = ctx.Destination()
	*w = ctx.World()

	slog.Info("[Player] Someone respawned", "player", p.Name(), "destination", *destination, "world", *w)
}

// HandleFoodLoss handles the player losing food. ctx.Cancel() may be called to cancel the food loss.
func (Handler) HandleFoodLoss(ectx *player.Context, from int, to *int) {
	ctx := context.NewFoodLossContext(from, *to)

	for h := range foodLossRegistry.All() {
		h.HandleFoodLoss(ectx.Val(), ctx)
	}

	*to = ctx.To()

	if ctx.Cancelled() {
		ectx.Cancel()
	}
}

// HandleHeal handles the player being healed by a healing source. ctx.Cancel() may be called to cancel
// the healing.
func (Handler) HandleHeal(ectx *player.Context, health *float64, src world.HealingSource) {
	ctx := context.NewHealContext(*health, src)

	for h := range healRegistry.All() {
		h.HandleHeal(ectx.Val(), ctx)
	}

	*health = ctx.Amount()

	if ctx.Cancelled() {
		ectx.Cancel()
	}
}

// HandleChat handles a player sending a chat message. ctx.Cancel() may be called to cancel the chat message.
func (Handler) HandleChat(ectx *player.Context, message *string) {
	ctx := context.NewChatContext(*message)

	for h := range chatRegistry.All() {
		h.HandleChat(ectx.Val(), ctx)
	}

	*message = ctx.Message()

	if ctx.Cancelled() {
		ectx.Cancel()
	}
}

// HandleChangeWorld handles when the player is added to a new world. before may be nil.
func (Handler) HandleChangeWorld(p *player.Player, before, after *world.World) {
	ctx := context.NewChangeWorldContext(before, after)

	for h := range changeWorldRegistry.All() {
		h.HandleChangeWorld(p, ctx)
	}

	after = ctx.After()
}

// HandleTeleport handles the teleportation of a player. ctx.Cancel() may be called to cancel it.
func (Handler) HandleTeleport(ectx *player.Context, pos mgl64.Vec3) {
	ctx := context.NewTeleportContext(pos)

	for h := range teleportRegistry.All() {
		h.HandleTeleport(ectx.Val(), ctx)
	}

	if ctx.Cancelled() {
		ectx.Cancel()
	}
}

// HandleMove handles the movement of a player. ctx.Cancel() may be called to cancel the movement event.
// The new position, yaw and pitch are passed.
func (Handler) HandleMove(ectx *player.Context, newPos mgl64.Vec3, rot cube.Rotation) {
	ctx := context.NewMoveContext(newPos, rot)

	for h := range moveRegistry.All() {
		h.HandleMove(ectx.Val(), ctx)
	}

	if ctx.Cancelled() {
		ectx.Cancel()
	}
}

// HandleQuit handles the player quitting the game.
func (Handler) HandleQuit(p *player.Player) {
	for h := range quitRegistry.All() {
		h.HandleQuit(p)
	}
}

// HandleItemUse handles the player using an item. ctx.Cancel() may be called to cancel the item use.
func (Handler) HandleItemUse(ectx *player.Context) {
	p := ectx.Val()
	ctx := context.NewItemUseContext(p.HeldItems())

	for h := range itemUseRegistry.All() {
		h.HandleItemUse(p, ctx)
	}

	if ctx.Cancelled() {
		ectx.Cancel()
	}
}

func (Handler) HandlePunchAir(ctx *player.Context) {
	for h := range punchAirRegistry.All() {
		h.HandlePunchAir(ctx.Val())
	}
}
