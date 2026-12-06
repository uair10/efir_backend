package shift

import (
	"fmt"
	"math"
	"strings"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// buildingNameFor добавляет "напарника", если постройка принадлежит другому посту.
func buildingNameFor(kind buildings.Type, owner, viewer posts.Post) string {
	name := buildings.Specs[kind].Name
	if owner != viewer {
		name += " напарника"
	}
	return name
}

// reportRows собирает статистику ночи с точки зрения получателя.
func (shift *Shift) reportRows(viewer posts.Post) []game.ReportRow {
	stats := &shift.stats
	mate := posts.OtherPost(viewer)
	var total int
	gates := make([]string, 0, len(grid.GateIDs))
	hits := make([]string, 0, len(grid.GateIDs))
	for _, gate := range grid.GateIDs {
		name := grid.Gates[gate].Name
		count := stats.Gates[gate]
		total += count
		gates = append(gates, fmt.Sprintf("%s %d", name, count))
		if count := stats.CoreHits[gate]; count > 0 {
			hits = append(hits, fmt.Sprintf("%s ×%d", name, count))
		}
	}
	main := shift.nightPlan.MainGate
	kills := fmt.Sprintf("вы %d · напарник %d", stats.Kills[viewer], stats.Kills[mate])
	if stats.Retreated > 0 {
		kills += fmt.Sprintf(" · ушли %d", stats.Retreated)
	}
	damage := math.Round(stats.CoreDamage)
	hurt := damage > 0
	core := fmt.Sprintf("без урона, %.0f%%", math.Ceil(shift.coreHP))
	if hurt {
		core = fmt.Sprintf("−%.0f%% (дошли до ядра: %s), осталось %.0f%%",
			damage, strings.Join(hits, ", "), math.Ceil(shift.coreHP))
	}
	lost := "ничего"
	if len(stats.Lost) > 0 {
		names := make([]string, 0, len(stats.Lost))
		for _, building := range stats.Lost {
			names = append(names, buildingNameFor(building.Type, building.Post, viewer)+" "+building.Square)
		}
		lost = strings.Join(names, ", ")
	}
	spilled := stats.Spilled[viewer] + stats.Spilled[mate]
	fuel := fmt.Sprintf("сожгли вы %d · напарник %d", stats.Burned[viewer], stats.Burned[mate])
	if spilled > 0 {
		fuel += fmt.Sprintf(" · вытекло %d", spilled)
	}
	fuel += fmt.Sprintf(" · на складе %d", shift.fuelStock)

	rows := []game.ReportRow{
		{Label: "Пришло", Value: fmt.Sprintf("%d отм., основной удар %s (%d)", total, grid.Gates[main].From, stats.Gates[main])},
		{Label: "Ворота", Value: strings.Join(gates, " · ")},
		{Label: "Уничтожено", Value: kills},
		{Label: "Ядро", Value: core, Bad: hurt},
		{Label: "Сломали мутанты", Value: lost, Bad: len(stats.Lost) > 0},
		{Label: "Топливо", Value: fuel, Bad: spilled > 0},
		{Label: "Лучшая турель", Value: shift.bestTurretText(viewer)},
		{Label: "Энергия", Value: fmt.Sprintf("+%d ⚡ от дизеля, +%d ⚡ на рассвете", stats.Diesel[viewer], stats.Gain[viewer])},
	}
	if len(stats.Bunker) > 0 {
		rows = append(rows, game.ReportRow{Label: "Бункер", Value: strings.Join(stats.Bunker, " · ")})
	}
	return rows
}

// bestTurretText выбирает лидера по числу убийств за ночь среди живых и уничтоженных турелей.
func (shift *Shift) bestTurretText(viewer posts.Post) string {
	var best DeadTurret
	var bestCell int
	// При равенстве выбираем живую турель первой, а среди живых — по порядку клеток.
	for cell, building := range shift.buildings {
		if building.Type == buildings.Turret &&
			(building.NightKills > best.Kills || building.NightKills == best.Kills && cell < bestCell) {
			best = DeadTurret{
				Post: building.Post, Square: grid.SquareName(building.X, building.Y), Kills: building.NightKills,
			}
			bestCell = cell
		}
	}
	// При равенстве среди уничтоженных остаётся турель, потерянная раньше.
	for _, turret := range shift.stats.DeadTurrets {
		if turret.Kills > best.Kills {
			best = turret
		}
	}
	if best.Kills == 0 {
		return "нет"
	}
	owner := "ваша"
	if best.Post != viewer {
		owner = "напарника"
	}
	return fmt.Sprintf("%s, %s: %d", owner, best.Square, best.Kills)
}
