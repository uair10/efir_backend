// Package game содержит правила и модель смены.
package game

// Vec2 - точка в клетках карты (может быть дробной).
type Vec2 struct{ X, Y float64 }

// Cell - клетка карты (целые координаты).
type Cell struct{ X, Y int }

const cellCenterOffset = 0.5

// center переводит целые координаты клетки в координаты её центра на непрерывной карте.
func (cell Cell) center() Vec2 {
	return Vec2{X: float64(cell.X) + cellCenterOffset, Y: float64(cell.Y) + cellCenterOffset}
}
