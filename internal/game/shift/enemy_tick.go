package shift

import (
	"fmt"
	"time"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// stepEnemy тратит остаток шага на движение или атаку после достижения центра клетки.
func (shift *Shift) stepEnemy(enemy *enemies.Enemy, dt time.Duration, update *Update) {
	enemy.Hit = max(0, enemy.Hit-dt)
	if enemy.Type == enemies.Revun {
		shift.updateRevun(enemy, dt, update)
	}
	spec := enemies.Specs[enemy.Type]
	for seconds := dt.Seconds(); seconds > 0 && !enemy.Dead; {
		if enemy.AtCore {
			shift.damageCore(enemies.CoreDamage(enemy.Type, seconds))
			return
		}
		if shift.attackBarricade(enemy, seconds, update) {
			return
		}
		next := shift.enemyDestination(enemy)
		if next == nil {
			return
		}
		if building := shift.buildingAt(next.X, next.Y); building != nil {
			if enemy.Type == enemies.Revun {
				enemy.Destination = nil
			} else {
				shift.attackBuilding(enemy, building, seconds, update)
			}
			return
		}
		seconds = shift.moveEnemy(enemy, *next, spec.Speed, seconds, update)
	}
}

// enemyDestination сохраняет выбранную клетку до конца шага, чтобы путь не менялся между кадрами.
func (shift *Shift) enemyDestination(enemy *enemies.Enemy) *grid.Cell {
	if enemy.Destination != nil {
		return enemy.Destination
	}
	from := grid.Vec2{X: enemy.X, Y: enemy.Y}
	cell := from.Cell()
	center, radius := enemy.RevunGoal()
	next := enemies.NextStep(enemy.Type, from, &shift.pathfinding, center, radius, shift.random)
	if next == cell {
		return nil
	}
	enemy.Destination = &next
	return enemy.Destination
}

// moveEnemy возвращает время, оставшееся после достижения следующего центра.
func (shift *Shift) moveEnemy(enemy *enemies.Enemy, next grid.Cell, speed, seconds float64, update *Update) float64 {
	result := enemies.Move(grid.Vec2{X: enemy.X, Y: enemy.Y}, next, speed, seconds)
	enemy.X, enemy.Y, enemy.Dir = result.Position.X, result.Position.Y, result.Direction
	if !result.Arrived {
		return 0
	}
	enemy.Destination = nil
	if enemy.Type != enemies.Revun && grid.IsCore(next.X, next.Y) {
		shift.enemyReachedCore(enemy, update)
	}
	return result.Remaining
}

// updateRevun ведёт таймер воя и меняет цель, когда прежний ретранслятор исчезает.
func (shift *Shift) updateRevun(enemy *enemies.Enemy, dt time.Duration, update *Update) {
	if enemy.TickHowl(dt, shift.random) {
		x := enemy.CurrentCell().X
		update.Events = append(update.Events, game.SoundEvent{Name: game.SoundHowl, X: &x})
	}
	previous := enemy.RelayTarget
	if previous != nil && shift.buildings[previous.Cell()] == previous {
		return
	}
	enemy.RelayTarget = enemies.NearestRelay(enemy.CurrentCell(), shift.buildings, &shift.pathfinding)
	if enemy.RelayTarget != previous {
		enemy.Destination = nil
	}
	if relay := enemy.RelayTarget; relay != nil {
		shift.announceRelayTarget(enemy, relay)
	}
}

// announceRelayTarget адресует предупреждение владельцу цели и его напарнику.
func (shift *Shift) announceRelayTarget(enemy *enemies.Enemy, relay *buildings.Building) {
	if !shift.firstNightMessage(fmt.Sprintf("rt%d:%d", enemy.ID, relay.Cell())) {
		return
	}
	owner, mate := relay.Post, posts.OtherPost(relay.Post)
	square := grid.SquareName(relay.X, relay.Y)
	shift.queueRadioMessage(game.RadioSystem, fmt.Sprintf("Ревун идёт на ретранслятор в %s!", square), 0,
		RadioOpts{Receiver: &owner, Level: game.LogLevelAlert})
	if !shift.participants[mate].Bot {
		shift.queueRadioMessage(game.RadioSystem, fmt.Sprintf("Ревун идёт на ретранслятор напарника в %s.", square), 0,
			RadioOpts{Receiver: &mate})
	}
}
