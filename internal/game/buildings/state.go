package buildings

import (
	"math"
	"time"

	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// HitDuration задаёт длительность вспышки после обычной атаки.
const HitDuration = 150 * time.Millisecond

// Building хранит состояние постройки в клетке карты.
type Building struct {
	Type       Type
	X, Y       int
	Post       posts.ID
	HP         float64
	MaxHP      float64
	Cooldown   time.Duration
	Angle      float64
	Jammed     bool
	Hit        time.Duration
	Kills      int
	NightKills int
}

// New создаёт постройку указанного типа в клетке поста.
func New(buildingType Type, posX, posY int, post posts.ID) *Building {
	hp := float64(Specs[buildingType].HP)
	return &Building{
		Type:  buildingType,
		X:     posX,
		Y:     posY,
		Post:  post,
		HP:    hp,
		MaxHP: hp,
	}
}

// Damage наносит урон и возвращает true, если постройка разрушена.
func (b *Building) Damage(dmg float64) bool {
	if dmg <= 0 {
		return false
	}
	b.HP = max(0, b.HP-dmg)
	b.Hit = HitDuration
	return b.HP <= 0
}

// TickCooldown уменьшает оставшееся время перезарядки турели.
func (b *Building) TickCooldown(dt time.Duration) {
	if dt > 0 {
		b.Cooldown = max(0, b.Cooldown-dt)
	}
}

// CanFire сообщает, готова ли турель к выстрелу.
func (b *Building) CanFire() bool {
	return b.Type == Turret && b.IsAlive() && b.Cooldown == 0
}

// Fire наводится на цель и возвращает урон, который надо применить.
func (b *Building) Fire(targetX, targetY float64) int {
	b.Cooldown = TurretRate
	center := b.Center()
	b.Angle = math.Atan2(targetY-center.Y, targetX-center.X)
	return TurretDmg
}

// IsAlive - постройка ещё стоит.
func (b *Building) IsAlive() bool { return b.HP > 0 }

// Cell - индекс клетки, на которой стоит постройка.
func (b *Building) Cell() int { return grid.CellIndex(b.X, b.Y) }

// Center возвращает точку, от которой считаются обзор, глушение и направление выстрела.
func (b *Building) Center() grid.Vec2 {
	return grid.Cell{X: b.X, Y: b.Y}.Center()
}
