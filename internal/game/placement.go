package game

import (
	"fmt"
	"math"
)

const salvageDivisor = 2

// initBuildings размещает стартовые постройки при запуске смены.
func (shift *Shift) initBuildings() {
	shift.buildings = make(map[int]*Building, len(EastStartBuildings)+len(DieselPos))
	shift.barricades = make(map[GateID]*Barricade)
	shift.pathToTargets = make(map[int][]float32)
	shift.fuelTank = make(map[Post]int)
	for _, placement := range EastStartBuildings {
		shift.addBuilding(PostEast, placement.Type, placement.X, placement.Y)
	}
	for _, post := range []Post{PostWest, PostEast} {
		cell := DieselPos[post]
		shift.addBuilding(post, BuildingDiesel, cell.X, cell.Y)
	}
}

// addBuilding размещает уже допущенную или стартовую постройку и инвалидирует поле путей.
func (shift *Shift) addBuilding(post Post, buildingType BuildingType, x, y int) *Building {
	building := NewBuilding(buildingType, x, y, post)
	shift.buildings[building.Cell()] = building
	shift.resetPathCaches()
	return building
}

// buildRefusal возвращает текст flash для первой причины отказа в порядке BR-9.1.
func (shift *Shift) buildRefusal(post Post, buildingType BuildingType, x, y int) string {
	if !isInteriorCell(x, y) {
		return "На краю карты строить нельзя: там ворота."
	}
	if IsCore(x, y) || shift.buildingAt(x, y) != nil {
		return "Клетка занята."
	}
	if IsDieselCell(x, y) {
		return "Место дизеля: утром бригада поставит его заново."
	}
	if shift.shaft.isPlacedAt(x, y) {
		return "Здесь выходит шахта лаборатории."
	}
	switch shift.visionAt(post, CellIndex(x, y)) {
	case hiddenCell:
		return "Здесь темно: радар сюда не достаёт."
	case jammedMateCell:
		return "Канал данных заглушен: эту клетку сейчас не видно."
	}
	if shift.hasEnemyAt(x, y) {
		return "На клетке мутант."
	}
	cost := Buildings[buildingType].Cost
	if shift.energy[post] < cost {
		return fmt.Sprintf("Не хватает энергии: нужно %d ⚡.", cost)
	}
	return ""
}

// hasEnemyAt проверяет клетку по текущей позиции живых мутантов.
func (shift *Shift) hasEnemyAt(x, y int) bool {
	for _, enemy := range shift.enemies {
		if !enemy.Dead && int(math.Floor(enemy.X)) == x && int(math.Floor(enemy.Y)) == y {
			return true
		}
	}
	return false
}

// isInteriorCell исключает внешний ряд клеток, на котором расположены ворота.
func isInteriorCell(x, y int) bool {
	return x > 0 && x < Cols-1 && y > 0 && y < Rows-1
}

// placeBuilding размещает постройку на карте.
func (shift *Shift) placeBuilding(post Post, buildingType BuildingType, posX, posY int) ShiftUpdate {
	if shift.phase != PhaseDay && shift.phase != PhaseNight {
		return ShiftUpdate{}
	}
	if !IsBuildable(buildingType) {
		return ShiftUpdate{}
	}
	if text := shift.buildRefusal(post, buildingType, posX, posY); text != "" {
		return flashReply(text)
	}
	building := shift.addBuilding(post, buildingType, posX, posY)
	shift.energy[post] -= Buildings[buildingType].Cost
	shift.recomputeVision()
	return shift.buildPlacedUpdate(*building)
}

// buildPlacedUpdate публикует событие размещения и запись журнала для каждого поста.
// Формулировка журнала зависит от того, кто получает событие.
func (shift *Shift) buildPlacedUpdate(building Building) ShiftUpdate {
	post := building.Post
	name := Buildings[building.Type].Name
	square := SquareName(building.X, building.Y)
	ownText := fmt.Sprintf("Построено: %s, %s", name, square)
	if PostOfX(building.X) != post {
		ownText += " (у напарника)"
	}
	ownLog := LogEvent{Night: shift.nightsPassed, Time: shift.timeLabel(), Level: LogLevelMinor, Text: ownText + "."}
	mateLog := ownLog
	mateLog.Text = fmt.Sprintf("Напарник поставил: %s, %s.", name, square)
	return ShiftUpdate{
		SnapshotChanged: true,
		Events:          []Event{BuildPlacedEvent{Building: building}},
		PostEvents:      map[Post][]Event{post: {ownLog}, OtherPost(post): {mateLog}},
	}
}

// buildingAt возвращает постройку в клетке или nil.
// Координаты - в клетках; ключ - CellIndex(x, y).
func (shift *Shift) buildingAt(x, y int) *Building {
	if !InBounds(x, y) {
		return nil
	}
	return shift.buildings[CellIndex(x, y)]
}

// demolishBuilding разбирает свою постройку и возвращает половину стоимости.
// Дизель не разбирается: "разобрать" его = слить канистру на склад.
func (shift *Shift) demolishBuilding(post Post, posX, posY int) ShiftUpdate {
	if shift.phase != PhaseDay && shift.phase != PhaseNight {
		return ShiftUpdate{}
	}
	building := shift.buildingAt(posX, posY)
	if building == nil {
		// нет постройки: может, это баррикада на воротах?
		for _, gate := range GateIDs {
			if _, ok := shift.barricades[gate]; ok && IsGateCell(gate, posX, posY) {
				return shift.removeBarricade(post, gate)
			}
		}
		return flashReply("Разбирать можно только свои постройки.")
	}
	if building.Post != post {
		return flashReply("Разбирать можно только свои постройки.")
	}
	if building.Type == BuildingDiesel {
		return shift.drainCanister(post)
	}

	refund := Buildings[building.Type].Cost / salvageDivisor
	shift.removeBuilding(building)
	shift.energy[post] += refund
	shift.recomputeVision()
	return ShiftUpdate{
		SnapshotChanged: true,
		Reply: []Event{FlashEvent{
			Text: fmt.Sprintf("%s разобрана, возврат %d ⚡.", Buildings[building.Type].Name, refund),
		}},
		Events: []Event{
			LogEvent{
				Night: shift.nightsPassed,
				Time:  shift.timeLabel(),
				Text:  fmt.Sprintf("Разобрано: %s, %s.", Buildings[building.Type].Name, SquareName(posX, posY)),
				Level: LogLevelMinor,
			},
		},
	}
}

// removeBuilding освобождает клетку и сбрасывает пути, зависевшие от постройки.
func (shift *Shift) removeBuilding(b *Building) {
	delete(shift.buildings, b.Cell())
	shift.resetPathCaches()
}

// drainCanister снимает одну канистру из бака дизеля обратно на склад.
// "Разобрать" дизель нельзя - только слить топливо.
func (shift *Shift) drainCanister(from Post) ShiftUpdate {
	if shift.phase != PhaseDay {
		return flashReply("Ночью топливо из бака не слить.")
	}
	if shift.fuelTank[from] < 1 {
		return flashReply("Бак дизеля пуст.")
	}

	shift.fuelTank[from]--
	shift.fuelStock++

	return ShiftUpdate{
		SnapshotChanged: true,
		Reply: []Event{FlashEvent{
			Text: fmt.Sprintf(
				"Канистра слита на склад. В баке %d, на складе %d.",
				shift.fuelTank[from], shift.fuelStock,
			),
		}},
		Events: []Event{
			LogEvent{
				Night: shift.nightsPassed,
				Time:  shift.timeLabel(),
				Text:  fmt.Sprintf("Канистра слита на склад: на складе %d.", shift.fuelStock),
				Level: LogLevelMinor,
			},
		},
	}
}

// removeBarricade убирает свою баррикаду с ворот и возвращает половину
// стоимости пропорционально остатку прочности.
func (shift *Shift) removeBarricade(from Post, gate GateID) ShiftUpdate {
	br, ok := shift.barricades[gate]
	if !ok {
		return ShiftUpdate{}
	}
	if br.Owner != from {
		return flashReply("Разобрать можно только свою баррикаду.")
	}

	refund := int(float64(BarricadeCost/salvageDivisor) * br.HP / br.Max)
	delete(shift.barricades, gate)
	shift.energy[from] += refund

	return ShiftUpdate{
		SnapshotChanged: true,
		Reply: []Event{FlashEvent{
			Text: fmt.Sprintf("Баррикада %s разобрана, возврат %d ⚡.", Gates[gate].Name, refund),
		}},
		Events: []Event{
			LogEvent{
				Night: shift.nightsPassed,
				Time:  shift.timeLabel(),
				Text:  fmt.Sprintf("Разобрана баррикада, ворота %s открыты.", Gates[gate].Name),
				Level: LogLevelMinor,
			},
		},
	}
}

// resetPathCaches сбрасывает кэш поля путей к ядру и
// поля путей к отдельным постройкам (ретранслятор, дизель).
func (shift *Shift) resetPathCaches() {
	shift.pathToCore = nil
	clear(shift.pathToTargets)
}
