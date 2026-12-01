package shift

import (
	"fmt"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/grid"
)

const salvageDivisor = 2

// initBuildings размещает стартовые постройки при запуске смены.
func (shift *Shift) initBuildings() {
	shift.buildings = make(map[int]*buildings.Building, len(EastStartBuildings)+len(buildings.DieselPos))
	shift.barricades = make(map[grid.GateID]*Barricade)
	shift.fuelTank = make(map[game.Post]int)
	for _, placement := range EastStartBuildings {
		shift.addBuilding(game.PostEast, placement.Type, placement.X, placement.Y)
	}
	for _, post := range []game.Post{game.PostWest, game.PostEast} {
		cell := buildings.DieselPos[post]
		shift.addBuilding(post, buildings.Diesel, cell.X, cell.Y)
	}
}

// addBuilding размещает уже допущенную или стартовую постройку и инвалидирует поле путей.
func (shift *Shift) addBuilding(post game.Post, buildingType buildings.Type, x, y int) *buildings.Building {
	building := buildings.New(buildingType, x, y, post)
	shift.buildings[building.Cell()] = building
	shift.pathfinding.SetBuilding(grid.Cell{X: building.X, Y: building.Y}, true)
	return building
}

// buildRefusal возвращает текст flash для первой причины отказа в порядке проверок размещения.
func (shift *Shift) buildRefusal(post game.Post, buildingType buildings.Type, x, y int) string {
	if !isInteriorCell(x, y) {
		return "На краю карты строить нельзя: там ворота."
	}
	if grid.IsCore(x, y) || shift.buildingAt(x, y) != nil {
		return "Клетка занята."
	}
	if buildings.IsDieselCell(x, y) {
		return "Место дизеля: утром бригада поставит его заново."
	}
	if shift.shaft.isPlacedAt(x, y) {
		return "Здесь выходит шахта лаборатории."
	}
	switch shift.visionAt(post, grid.CellIndex(x, y)) {
	case hiddenCell:
		return "Здесь темно: радар сюда не достаёт."
	case jammedMateCell:
		return "Канал данных заглушен: эту клетку сейчас не видно."
	}
	if shift.hasEnemyAt(x, y) {
		return "На клетке мутант."
	}
	cost := buildings.Specs[buildingType].Cost
	if shift.energy[post] < cost {
		return fmt.Sprintf("Не хватает энергии: нужно %d ⚡.", cost)
	}
	return ""
}

// hasEnemyAt проверяет клетку по текущей позиции живых мутантов.
func (shift *Shift) hasEnemyAt(x, y int) bool {
	for _, enemy := range shift.enemies {
		if !enemy.Dead && enemy.CurrentCell() == (grid.Cell{X: x, Y: y}) {
			return true
		}
	}
	return false
}

// isInteriorCell исключает внешний ряд клеток, на котором расположены ворота.
func isInteriorCell(x, y int) bool {
	return x > 0 && x < grid.Cols-1 && y > 0 && y < grid.Rows-1
}

// placeBuilding размещает постройку на карте.
func (shift *Shift) placeBuilding(post game.Post, buildingType buildings.Type, posX, posY int) Update {
	if shift.phase != game.PhaseDay && shift.phase != game.PhaseNight {
		return Update{}
	}
	if !buildings.IsBuildable(buildingType) {
		return Update{}
	}
	if text := shift.buildRefusal(post, buildingType, posX, posY); text != "" {
		return flashReply(text)
	}
	building := shift.addBuilding(post, buildingType, posX, posY)
	shift.energy[post] -= buildings.Specs[buildingType].Cost
	shift.recomputeVision()
	return shift.buildPlacedUpdate(*building)
}

// buildPlacedUpdate публикует событие размещения и запись журнала для каждого поста.
// Формулировка журнала зависит от того, кто получает событие.
func (shift *Shift) buildPlacedUpdate(building buildings.Building) Update {
	post := building.Post
	name := buildings.Specs[building.Type].Name
	square := grid.SquareName(building.X, building.Y)
	ownText := fmt.Sprintf("Построено: %s, %s", name, square)
	if grid.PostOfX(building.X) != post {
		ownText += " (у напарника)"
	}
	ownLog := game.LogEvent{Night: shift.nightNumber, Time: shift.timeLabel(), Level: game.LogLevelMinor, Text: ownText + "."}
	mateLog := ownLog
	mateLog.Text = fmt.Sprintf("Напарник поставил: %s, %s.", name, square)
	return Update{
		SnapshotChanged: true,
		Events:          []game.Event{game.BuildPlacedEvent{Building: building}},
		PostEvents:      map[game.Post][]game.Event{post: {ownLog}, game.OtherPost(post): {mateLog}},
	}
}

// buildingAt возвращает постройку в клетке или nil.
// Координаты - в клетках; ключ - grid.CellIndex(x, y).
func (shift *Shift) buildingAt(x, y int) *buildings.Building {
	if !grid.InBounds(x, y) {
		return nil
	}
	return shift.buildings[grid.CellIndex(x, y)]
}

// demolishBuilding разбирает свою постройку и возвращает половину стоимости.
// Дизель не разбирается: "разобрать" его = слить канистру на склад.
func (shift *Shift) demolishBuilding(post game.Post, posX, posY int) Update {
	if shift.phase != game.PhaseDay && shift.phase != game.PhaseNight {
		return Update{}
	}
	building := shift.buildingAt(posX, posY)
	if building == nil {
		// нет постройки: может, это баррикада на воротах?
		for _, gate := range grid.GateIDs {
			if _, ok := shift.barricades[gate]; ok && grid.IsGateCell(gate, posX, posY) {
				return shift.removeBarricade(post, gate)
			}
		}
		return flashReply("Разбирать можно только свои постройки.")
	}
	if building.Post != post {
		return flashReply("Разбирать можно только свои постройки.")
	}
	if building.Type == buildings.Diesel {
		return shift.drainCanister(post)
	}

	refund := buildings.Specs[building.Type].Cost / salvageDivisor
	shift.removeBuilding(building)
	shift.energy[post] += refund
	shift.recomputeVision()
	return Update{
		SnapshotChanged: true,
		Reply: []game.Event{game.FlashEvent{
			Text: fmt.Sprintf("%s разобрана, возврат %d ⚡.", buildings.Specs[building.Type].Name, refund),
		}},
		Events: []game.Event{
			game.LogEvent{
				Night: shift.nightNumber,
				Time:  shift.timeLabel(),
				Text:  fmt.Sprintf("Разобрано: %s, %s.", buildings.Specs[building.Type].Name, grid.SquareName(posX, posY)),
				Level: game.LogLevelMinor,
			},
		},
	}
}

// removeBuilding освобождает клетку и сбрасывает пути, зависевшие от постройки.
func (shift *Shift) removeBuilding(b *buildings.Building) {
	delete(shift.buildings, b.Cell())
	shift.pathfinding.SetBuilding(grid.Cell{X: b.X, Y: b.Y}, false)
}

// drainCanister снимает одну канистру из бака дизеля обратно на склад.
// "Разобрать" дизель нельзя - только слить топливо.
func (shift *Shift) drainCanister(from game.Post) Update {
	if shift.phase != game.PhaseDay {
		return flashReply("Ночью топливо из бака не слить.")
	}
	if shift.fuelTank[from] < 1 {
		return flashReply("Бак дизеля пуст.")
	}

	shift.fuelTank[from]--
	shift.fuelStock++

	return Update{
		SnapshotChanged: true,
		Reply: []game.Event{game.FlashEvent{
			Text: fmt.Sprintf(
				"Канистра слита на склад. В баке %d, на складе %d.",
				shift.fuelTank[from], shift.fuelStock,
			),
		}},
		Events: []game.Event{
			game.LogEvent{
				Night: shift.nightNumber,
				Time:  shift.timeLabel(),
				Text:  fmt.Sprintf("Канистра слита на склад: на складе %d.", shift.fuelStock),
				Level: game.LogLevelMinor,
			},
		},
	}
}

// removeBarricade убирает свою баррикаду с ворот и возвращает половину
// стоимости пропорционально остатку прочности.
func (shift *Shift) removeBarricade(from game.Post, gate grid.GateID) Update {
	br, ok := shift.barricades[gate]
	if !ok {
		return Update{}
	}
	if br.Owner != from {
		return flashReply("Разобрать можно только свою баррикаду.")
	}

	refund := int(float64(game.BarricadeCost/salvageDivisor) * br.HP / br.MaxHP)
	delete(shift.barricades, gate)
	shift.energy[from] += refund

	return Update{
		SnapshotChanged: true,
		Reply: []game.Event{game.FlashEvent{
			Text: fmt.Sprintf("Баррикада %s разобрана, возврат %d ⚡.", grid.Gates[gate].Name, refund),
		}},
		Events: []game.Event{
			game.LogEvent{
				Night: shift.nightNumber,
				Time:  shift.timeLabel(),
				Text:  fmt.Sprintf("Разобрана баррикада, ворота %s открыты.", grid.Gates[gate].Name),
				Level: game.LogLevelMinor,
			},
		},
	}
}
