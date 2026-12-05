package shift

import (
	"slices"

	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
)

// planNight планирует следующую ночь с учётом направления предыдущего удара.
func (shift *Shift) planNight() {
	shift.nightPlan = enemies.PlanNight(shift.nightNumber, nightDuration, shift.nightPlan.MainGate, shift.random)
}

// randomIndex возвращает случайный индекс от нуля до length − 1.
func (shift *Shift) randomIndex(length int) int {
	return int(shift.random() * float64(length))
}

// gateFlow описывает прогноз выхода через ворота с учётом текущих баррикад.
type gateFlow struct {
	spawns        []enemies.Spawn // Свои мутанты и те, кто может прийти в обход.
	count         float64         // Ожидаемое число выходов с учётом доли обходного потока.
	closed        bool
	enemiesAround int           // Сколько мутантов уйдёт в обход этих ворот.
	to            []grid.GateID // Открытые ворота для обхода.
	via           float64       // Ожидаемое число мутантов с закрытых соседних ворот.
	from          []grid.GateID // Закрытые ворота, с которых возможен обход сюда.
}

// gateFlow рассчитывает прогноз по тому же правилу маршрутизации, что и спавн.
// Поток с закрытых ворот делится поровну между доступными выходами.
func (shift *Shift) gateFlow(gate grid.GateID) gateFlow {
	isClosed := func(candidate grid.GateID) bool { return shift.barricades[candidate] != nil }
	flow := gateFlow{closed: isClosed(gate)}
	for _, spawn := range shift.nightPlan.Spawns {
		if spawn.Gate != gate {
			continue
		}
		if flow.closed && spawn.Type != enemies.Tusha {
			flow.enemiesAround++
			continue
		}
		flow.spawns = append(flow.spawns, spawn)
	}
	flow.count = float64(len(flow.spawns))
	if flow.closed {
		probe := enemies.Spawn{Gate: gate, Type: enemies.Shakal}
		flow.to = enemies.SpawnGates(probe, isClosed)
		return flow
	}

	for _, neighbor := range grid.NeighboringGates[gate] {
		if !isClosed(neighbor) {
			continue
		}
		before := len(flow.spawns)
		for _, spawn := range shift.nightPlan.Spawns {
			if spawn.Gate != neighbor {
				continue
			}
			exits := enemies.SpawnGates(spawn, isClosed)
			if slices.Contains(exits, gate) {
				flow.spawns = append(flow.spawns, spawn)
				flow.via += 1 / float64(len(exits))
			}
		}
		if len(flow.spawns) > before {
			flow.from = append(flow.from, neighbor)
		}
	}
	flow.count += flow.via
	return flow
}

// hasRevun сообщает, может ли ревун выйти через разведанные ворота.
func (flow gateFlow) hasRevun() bool {
	return slices.ContainsFunc(flow.spawns, func(spawn enemies.Spawn) bool {
		return spawn.Type == enemies.Revun
	})
}
