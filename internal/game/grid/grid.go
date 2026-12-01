// Package grid описывает геометрию карты и поиск путей.
package grid

import "math"

// Размеры карты и координаты ядра.
const (
	Cols = 30
	Rows = 20
	// Mid - граница Запада и Востока по x.
	Mid = 15
	// CoreX и CoreY задают центр ядра.
	CoreX = 15
	CoreY = 10
)

// Vec2 - точка в клетках карты (может быть дробной).
type Vec2 struct{ X, Y float64 }

// Cell - клетка карты (целые координаты).
type Cell struct{ X, Y int }

const cellCenterOffset = 0.5

// Center переводит целые координаты клетки в координаты её центра на непрерывной карте.
func (cell Cell) Center() Vec2 {
	return Vec2{X: float64(cell.X) + cellCenterOffset, Y: float64(cell.Y) + cellCenterOffset}
}

// CellIndex - линейный индекс клетки.
func CellIndex(x, y int) int { return y*Cols + x }

// InBounds - клетка в пределах карты.
func InBounds(x, y int) bool {
	return x >= 0 && y >= 0 && x < Cols && y < Rows
}

// IsCore - клетка ядра.
func IsCore(x, y int) bool {
	return (x == CoreX-1 || x == CoreX) && (y == CoreY-1 || y == CoreY)
}

// Cell возвращает клетку, содержащую точку на непрерывной карте.
func (v Vec2) Cell() Cell {
	return Cell{X: int(math.Floor(v.X)), Y: int(math.Floor(v.Y))}
}

// FillCircle записывает 1 в клетки массива v, чьи центры попадают в круг
// радиуса r с центром (cx, cy). Координаты - в клетках, центр клетки (x+0.5, y+0.5).
// Используется для обзора ядра, радаров и радиуса глушения.
func FillCircle(v []uint8, cx, cy, r float64) {
	y0 := max(0, int(math.Floor(cy-r)))
	y1 := min(Rows-1, int(math.Ceil(cy+r)))
	x0 := max(0, int(math.Floor(cx-r)))
	x1 := min(Cols-1, int(math.Ceil(cx+r)))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			center := Cell{X: x, Y: y}.Center()
			if math.Hypot(center.X-cx, center.Y-cy) <= r {
				v[CellIndex(x, y)] = 1
			}
		}
	}
}
