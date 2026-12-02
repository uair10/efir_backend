package enemies

import (
	"time"

	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// HitEffect задаёт длительность визуального эффекта попадания.
type HitEffect time.Duration

// HitByTurret показывает попадание снаряда турели.
const HitByTurret HitEffect = HitEffect(120 * time.Millisecond)

// Enemy - мутант в мире.
type Enemy struct {
	ID   int
	Type Type
	Gate grid.GateID
	Post posts.ID

	X, Y float64 // позиция в клетках

	HP, MaxHP float64
	Hit       time.Duration // оставшееся время вспышки от попадания
	Dir       float64       // радианы для отрисовки

	howlRemaining time.Duration
	BreachGate    grid.GateID         // туша ломит баррикаду, пока она стоит
	Destination   *grid.Cell          // следующий центр клетки на маршруте
	RelayTarget   *buildings.Building // текущая цель ревуна
	AtCore        bool
	Dead          bool
}

// CurrentCell возвращает клетку, которую мутант занимает между центрами клеток.
func (enemy *Enemy) CurrentCell() grid.Cell {
	return (grid.Vec2{X: enemy.X, Y: enemy.Y}).Cell()
}
