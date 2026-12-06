package shift

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// stepTurrets продвигает перезарядку и стреляет в порядке клеток карты.
// Порядок определяет, какой турели засчитается убийство общей цели.
func (shift *Shift) stepTurrets(dt time.Duration, update *Update) {
	for _, index := range slices.Sorted(maps.Keys(shift.buildings)) {
		turret := shift.buildings[index]
		if turret.Type != buildings.Turret {
			continue
		}
		turret.Cooldown = max(0, turret.Cooldown-dt)
		if turret.Cooldown > 0 {
			continue
		}

		target := shift.turretTarget(turret)
		if target == nil {
			continue
		}
		center := turret.Center()
		turret.Cooldown = buildings.TurretRate
		turret.Angle = math.Atan2(target.Y-center.Y, target.X-center.X)
		target.HP = max(0, target.HP-buildings.TurretDmg)
		target.Hit = time.Duration(enemies.HitByTurret)
		shift.emitTurretShot(turret, target, update)
		if target.HP == 0 {
			shift.recordTurretKill(turret, target, update)
		}
	}
}

// turretTarget выбирает видимого мутанта в радиусе по стоимости пути к ядру.
func (shift *Shift) turretTarget(turret *buildings.Building) *enemies.Enemy {
	center := turret.Center()
	var target *enemies.Enemy
	bestCost := grid.UnreachableCost
	for _, enemy := range shift.enemies {
		cell := enemy.CurrentCell()
		if enemy.Dead || !grid.InBounds(cell.X, cell.Y) ||
			!shift.seesCell(turret.Post, grid.CellIndex(cell.X, cell.Y)) ||
			math.Hypot(enemy.X-center.X, enemy.Y-center.Y) > buildings.TurretRange {
			continue
		}
		cost := shift.pathfinding.CostToCore(cell)
		if cost < bestCost {
			target, bestCost = enemy, cost
		}
	}
	return target
}

// emitTurretShot адресует трассу и звук каждому посту, который видит цель.
func (shift *Shift) emitTurretShot(turret *buildings.Building, target *enemies.Enemy, update *Update) {
	cell := target.CurrentCell()
	index := grid.CellIndex(cell.X, cell.Y)
	center := turret.Center()
	shot := game.ShotEvent{X1: center.X, Y1: center.Y, X2: target.X, Y2: target.Y, Post: turret.Post}
	x := turret.X
	for post, participant := range shift.participants {
		if !participant.Bot && shift.seesCell(post, index) {
			update.addPostEvents(post, shot, game.SoundEvent{Name: game.SoundShot, X: &x, Mine: post == turret.Post})
		}
	}
}

// recordTurretKill исключает цель из боя и обновляет журнал и статистику смены.
func (shift *Shift) recordTurretKill(turret *buildings.Building, target *enemies.Enemy, update *Update) {
	target.Dead = true
	turret.Kills++
	turret.NightKills++
	shift.stats.Kills[turret.Post]++
	spec := enemies.Specs[target.Type]
	square := grid.SquareName(turret.X, turret.Y)
	level := game.LogLevelMinor
	if target.Type == enemies.Revun {
		level = game.LogLevelInfo
		shift.queueRadioMessage(game.RadioSystem, "Ревун уничтожен. Вой стих.", 0, RadioOpts{NoLog: true})
		shift.updateFon(shift.liveRevuns())
	}
	shift.nightLogForPlayers(update, level, func(viewer posts.Post) string {
		name := "Турель"
		if turret.Post != viewer {
			name += " нап."
		}
		return fmt.Sprintf("%s %s › %s %s.", name, square, strings.ToLower(spec.Name), spec.DestroyedText)
	})
}
