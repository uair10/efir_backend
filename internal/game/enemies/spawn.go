package enemies

import "github.com/uair10/efir_backend/internal/game/grid"

// SpawnGates перечисляет доступные ворота с учётом баррикад.
func SpawnGates(spawn Spawn, closed func(grid.GateID) bool) []grid.GateID {
	if !closed(spawn.Gate) || spawn.Type == Tusha {
		return []grid.GateID{spawn.Gate}
	}
	var open []grid.GateID
	for _, gate := range grid.NeighboringGates[spawn.Gate] {
		if !closed(gate) {
			open = append(open, gate)
		}
	}
	return open
}

// SpawnCells перечисляет свободные клетки выхода. Для прорыва доступны три центральные клетки.
func SpawnCells(gate grid.GateID, breach bool, occupied func(grid.Cell) bool) []grid.Cell {
	cells := grid.GateCells[gate]
	const half = 2
	if breach {
		mid := len(cells) / half
		cells = cells[mid-1 : mid+half]
	}
	free := make([]grid.Cell, 0, len(cells))
	for _, cell := range cells {
		if !occupied(cell) {
			free = append(free, cell)
		}
	}
	return free
}
