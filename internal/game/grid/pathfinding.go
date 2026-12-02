package grid

import "math"

const pathTieBreak = 0.3

// Pathfinding хранит занятость клеток и кэш полей путей для одной симуляции.
// Нулевое значение соответствует пустой карте.
type Pathfinding struct {
	buildings       [Cols * Rows]bool
	core            *FlowField
	targets         map[Cell]*FlowField
	avoidanceFields map[approachGoal]*FlowField
}

// SetBuilding отмечает наличие постройки и сбрасывает кэш полей при изменении
// занятости клетки. Клетки за пределами карты пропускаются.
func (p *Pathfinding) SetBuilding(cell Cell, present bool) {
	if !InBounds(cell.X, cell.Y) {
		return
	}
	index := CellIndex(cell.X, cell.Y)
	if p.buildings[index] == present {
		return
	}
	p.buildings[index] = present
	p.core = nil
	clear(p.targets)
	clear(p.avoidanceFields)
}

// NextStep выбирает соседа с наименьшей суммой стоимости из поля и случайной
// добавки из [0, 0.3). Функция random возвращает число из [0, 1) от генератора
// симуляции. При target == nil цель - ядро. Мутант остаётся на месте, если
// он уже у цели либо его клетка или цель находятся за пределами карты.
func (p *Pathfinding) NextStep(from Cell, target *Cell, random func() float64) Cell {
	if !InBounds(from.X, from.Y) || (target != nil && !InBounds(target.X, target.Y)) {
		return from
	}
	return nextFlowStep(from, p.field(target), random)
}

// NextStepAvoidingBuildings ведёт к доступной клетке внутри радиуса цели в обход построек.
func (p *Pathfinding) NextStepAvoidingBuildings(from Cell, center Vec2, radius float64, random func() float64) Cell {
	if !InBounds(from.X, from.Y) {
		return from
	}
	return nextFlowStep(from, p.avoidanceField(center, radius), random)
}

// DistanceAvoidingBuildings возвращает длину пути до зоны вокруг цели и признак её доступности.
func (p *Pathfinding) DistanceAvoidingBuildings(from Cell, center Vec2, radius float64) (int, bool) {
	if !InBounds(from.X, from.Y) {
		return 0, false
	}
	cost := p.avoidanceField(center, radius)[CellIndex(from.X, from.Y)]
	return cost, cost != UnreachableCost
}

// CostToCore возвращает стоимость клетки по полю путей к ядру.
// Для клеток вне карты и без маршрута возвращает UnreachableCost.
func (p *Pathfinding) CostToCore(cell Cell) int {
	if !InBounds(cell.X, cell.Y) {
		return UnreachableCost
	}
	return p.field(nil)[CellIndex(cell.X, cell.Y)]
}

// nextFlowStep выбирает соседнюю клетку с минимальной стоимостью пути.
func nextFlowStep(from Cell, field *FlowField, random func() float64) Cell {
	if field[CellIndex(from.X, from.Y)] == 0 {
		return from
	}

	// Стоимости целые, а добавка меньше единицы, поэтому она влияет только
	// на выбор между соседями с одинаковой стоимостью.
	best := from
	bestScore := float64(UnreachableCost)
	for _, offset := range cardinalOffsets {
		next := Cell{X: from.X + offset.X, Y: from.Y + offset.Y}
		if !InBounds(next.X, next.Y) {
			continue
		}
		score := float64(field[CellIndex(next.X, next.Y)]) + random()*pathTieBreak
		if score < bestScore {
			best, bestScore = next, score
		}
	}
	return best
}

func (p *Pathfinding) field(target *Cell) *FlowField {
	hasBuilding := func(index int) bool { return p.buildings[index] }
	if target == nil {
		if p.core == nil {
			field := ComputeFlowField(hasBuilding, nil)
			p.core = &field
		}
		return p.core
	}
	if field := p.targets[*target]; field != nil {
		return field
	}
	if p.targets == nil {
		p.targets = make(map[Cell]*FlowField)
	}
	field := ComputeFlowField(hasBuilding, []Cell{*target})
	p.targets[*target] = &field
	return &field
}

type approachGoal struct {
	center Vec2
	radius float64
}

// avoidanceField ведёт к доступным клеткам внутри радиуса глушения цели.
func (p *Pathfinding) avoidanceField(center Vec2, radius float64) *FlowField {
	goal := approachGoal{center: center, radius: radius}
	if field := p.avoidanceFields[goal]; field != nil {
		return field
	}
	targets := make([]Cell, 0)
	for index, occupied := range &p.buildings {
		if occupied {
			continue
		}
		cell := Cell{X: index % Cols, Y: index / Cols}
		point := cell.Center()
		if math.Hypot(point.X-center.X, point.Y-center.Y) <= radius {
			targets = append(targets, cell)
		}
	}
	field := buildFlowField(nil, targets, func(index int) bool { return p.buildings[index] })
	if p.avoidanceFields == nil {
		p.avoidanceFields = make(map[approachGoal]*FlowField)
	}
	p.avoidanceFields[goal] = &field
	return &field
}
