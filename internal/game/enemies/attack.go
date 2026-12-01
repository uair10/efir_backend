package enemies

import "github.com/uair10/efir_backend/internal/game/grid"

// CellDamage задаёт урон постройке в конкретной клетке.
type CellDamage struct {
	Cell   grid.Cell
	Damage float64
}

// BuildingAttack описывает урон цели и соседним клеткам за шаг атаки.
type BuildingAttack struct {
	Direct float64
	Splash []CellDamage
	Burst  bool // Нарыв взрывается и исчезает после атаки.
}

// AttackBuilding рассчитывает урон без доступа к состоянию построек.
// Взрыв поражает восемь соседей, включая диагонали, в порядке строк карты.
func AttackBuilding(kind Type, target grid.Cell, seconds float64) BuildingAttack {
	if kind != Naryv {
		return BuildingAttack{Direct: GnawDamage(kind, seconds)}
	}
	const neighborCount = 8
	hits := make([]CellDamage, 0, neighborCount)
	for y := target.Y - 1; y <= target.Y+1; y++ {
		for x := target.X - 1; x <= target.X+1; x++ {
			cell := grid.Cell{X: x, Y: y}
			if cell != target && grid.InBounds(x, y) {
				hits = append(hits, CellDamage{Cell: cell, Damage: naryvSplash})
			}
		}
	}
	return BuildingAttack{Direct: naryvBurst, Splash: hits, Burst: true}
}

// GnawDamage возвращает урон постройке или баррикаде за прошедшие секунды.
func GnawDamage(kind Type, seconds float64) float64 {
	return Specs[kind].BuildingDPS * seconds
}

// CoreDamage возвращает урон мутанта, который уже добрался до ядра и грызёт его.
func CoreDamage(kind Type, seconds float64) float64 {
	return Specs[kind].CoreDPS * seconds
}

// CoreBurst возвращает разовый урон при достижении ядра. Ноль означает, что мутант остаётся у ядра.
func CoreBurst(kind Type) int {
	if kind == Naryv {
		return naryvCore
	}
	return 0
}
