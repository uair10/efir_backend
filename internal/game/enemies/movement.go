package enemies

import (
	"math"

	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/grid"
)

// Movement описывает положение и остаток времени после движения к центру клетки.
type Movement struct {
	Position  grid.Vec2
	Direction float64
	Remaining float64
	Arrived   bool
}

// Move расходует время на движение к следующей клетке.
func Move(from grid.Vec2, next grid.Cell, speed, seconds float64) Movement {
	center := next.Center()
	dx, dy := center.X-from.X, center.Y-from.Y
	direction := math.Atan2(dy, dx)
	distance := math.Hypot(dx, dy)
	travel := speed * seconds
	if distance > travel {
		return Movement{
			Position:  grid.Vec2{X: from.X + dx/distance*travel, Y: from.Y + dy/distance*travel},
			Direction: direction,
		}
	}
	return Movement{Position: center, Direction: direction, Remaining: seconds - distance/speed, Arrived: true}
}

// NextStep выбирает путь к ядру или ведёт ревуна в зону глушения в обход построек.
func NextStep(kind Type, from grid.Vec2, paths *grid.Pathfinding, goal grid.Vec2, radius float64, random func() float64) grid.Cell {
	cell := from.Cell()
	if kind != Revun {
		return paths.NextStep(cell, nil, random)
	}
	if math.Hypot(from.X-goal.X, from.Y-goal.Y) <= radius {
		return cell
	}
	return paths.NextStepAvoidingBuildings(cell, goal, radius, random)
}

// RevunGoal возвращает центр и радиус зоны, в которой ревун останавливается.
func (enemy *Enemy) RevunGoal() (grid.Vec2, float64) {
	if target := enemy.RelayTarget; target != nil {
		return target.Center(), HoverRelay
	}
	return grid.Vec2{X: grid.CoreX, Y: grid.CoreY}, HoverCore
}

// NearestRelay выбирает ближайший доступный ретранслятор любого поста.
// Порядок клеток разрешает ничьи детерминированно при одинаковых координатах.
func NearestRelay(cell grid.Cell, placed map[int]*buildings.Building, paths *grid.Pathfinding) *buildings.Building {
	var bestCost int
	var nearest *buildings.Building
	bestIndex := grid.Cols * grid.Rows
	for index, relay := range placed {
		if relay.Type != buildings.Relay {
			continue
		}
		cost, reachable := paths.DistanceAvoidingBuildings(cell, relay.Center(), HoverRelay)
		if reachable && (nearest == nil || cost < bestCost || (cost == bestCost && index < bestIndex)) {
			bestCost, bestIndex, nearest = cost, index, relay
		}
	}
	return nearest
}

// JamRadius задаёт дальность глушения ядра, радара и ретранслятора.
const JamRadius = 4.5

// Jams проверяет, попала ли цель в зону глушения ревуна.
func (enemy *Enemy) Jams(target grid.Vec2) bool {
	return enemy.Type == Revun && math.Hypot(enemy.X-target.X, enemy.Y-target.Y) <= JamRadius
}
