package game

import (
	"math"
	"time"
)

const fonShieldRadioDelay = 400 * time.Millisecond

// activateFonShield срабатывает, когда последний ревун исчез, а у бункера
// есть заряд установки лаборатории. Гасит Фон сразу, не дожидаясь FonAfter.
func (shift *Shift) activateFonShield() {
	if shift.fonShield <= 0 || shift.phase != PhaseNight {
		return
	}
	shift.fonShield--
	shift.fonUntil = shift.gameTime
	shift.queueRadioMessage(RadioSystem, "Установка лаборатории сработала: Фон спал сразу за ревуном.", fonShieldRadioDelay, RadioOpts{})
	shift.stats.Bunker = append(shift.stats.Bunker, "установка лаборатории сбила Фон")
}

// recomputeVision пересчитывает обзор и глушение.
// Вызывается после каждого изменения построек, врагов и фазы.
func (shift *Shift) recomputeVision() {
	revuns := shift.liveRevuns()
	shift.coreJammed = isCoreJammed(revuns)
	shift.resetVision()
	shift.markRadars(revuns)
	shift.updateFon(revuns)

	fon := len(revuns) > 0 || shift.gameTime < shift.fonUntil
	relay := shift.hasWorkingRelay()
	shift.etherNoise = fon && !relay
	shift.setJam(shift.radioSilence || shift.etherNoise, relay, fon, len(revuns) > 0)
}

// fillCircle записывает 1 в клетки массива v, чьи центры попадают в круг
// радиуса r с центром (cx, cy). Координаты - в клетках, центр клетки (x+0.5, y+0.5).
// Используется для обзора ядра, радаров и радиуса глушения.
func fillCircle(v []uint8, cx, cy, r float64) {
	y0 := max(0, int(math.Floor(cy-r)))
	y1 := min(Rows-1, int(math.Ceil(cy+r)))
	x0 := max(0, int(math.Floor(cx-r)))
	x1 := min(Cols-1, int(math.Ceil(cx+r)))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			center := Cell{X: x, Y: y}.center()
			if math.Hypot(center.X-cx, center.Y-cy) <= r {
				v[CellIndex(x, y)] = 1
			}
		}
	}
}

const (
	hiddenCell     = '0'
	ownCell        = '1'
	mateCell       = '2'
	jammedMateCell = '3'
)

// visionAt отличает потерю обзора напарника от клетки вне обоих обзоров.
func (shift *Shift) visionAt(post Post, index int) byte {
	if shift.visibility[post][index] != 0 {
		return ownCell
	}
	if shift.visibility[OtherPost(post)][index] == 0 {
		return hiddenCell
	}
	if shift.channelJammed {
		return jammedMateCell
	}
	return mateCell
}

// liveRevuns возвращает живых ревунов.
func (shift *Shift) liveRevuns() []*Enemy {
	revuns := make([]*Enemy, 0, len(shift.enemies))
	for _, enemy := range shift.enemies {
		if enemy.Type == EnemyRevun && !enemy.Dead {
			revuns = append(revuns, enemy)
		}
	}
	return revuns
}

// isCoreJammed сообщает, ослеплён ли радар ядра: ревун в радиусе глушения.
func isCoreJammed(revuns []*Enemy) bool {
	for _, enemy := range revuns {
		if math.Hypot(enemy.X-CoreX, enemy.Y-CoreY) <= JamRadius {
			return true
		}
	}
	return false
}

// resetVision очищает обзор постов и заново рисует круг ядра, если оно не заглушено.
func (shift *Shift) resetVision() {
	for _, post := range []Post{PostWest, PostEast} {
		v := shift.visibility[post]
		for i := range v {
			v[i] = 0
		}
		if !shift.coreJammed {
			fillCircle(v, CoreX, CoreY, CoreVision)
		}
	}
}

// markRadars пересчитывает глушение радаров и ретрансляторов и рисует их обзор.
func (shift *Shift) markRadars(revuns []*Enemy) {
	for _, building := range shift.buildings {
		if building.Type != BuildingRadar && building.Type != BuildingRelay {
			continue
		}
		building.Jammed = buildingJammed(building, revuns)
		if building.Type == BuildingRadar && !building.Jammed {
			center := building.Center()
			fillCircle(shift.visibility[building.Post], center.X, center.Y, RadarVision)
		}
	}
}

// buildingJammed сообщает, попадает ли постройка в радиус глушения любого ревуна.
func buildingJammed(building *Building, revuns []*Enemy) bool {
	center := building.Center()
	for _, enemy := range revuns {
		if math.Hypot(enemy.X-center.X, enemy.Y-center.Y) <= JamRadius {
			return true
		}
	}
	return false
}

// updateFon обновляет срок Фона и ловит момент, когда последний ревун стих.
func (shift *Shift) updateFon(revuns []*Enemy) {
	if len(revuns) > 0 {
		shift.hadRevun = true
		return
	}
	if shift.hadRevun {
		shift.hadRevun = false
		shift.fonUntil = shift.gameTime + FonAfter
		shift.activateFonShield()
	}
}

// hasWorkingRelay сообщает, есть ли ретранслятор, не заглушённый ревуном.
func (shift *Shift) hasWorkingRelay() bool {
	for _, building := range shift.buildings {
		if building.Type == BuildingRelay && !building.Jammed {
			return true
		}
	}
	return false
}

// setJam применяет новое состояние канала данных и один раз озвучивает переход.
func (shift *Shift) setJam(jam, relay, fon, hasRevun bool) {
	if jam == shift.channelJammed {
		return
	}
	shift.channelJammed = jam
	if jam {
		shift.sayJamOn(hasRevun)
	} else {
		shift.sayJamOff(relay && fon)
	}
}

// sayJamOn выбирает реплику по причине потери канала.
func (shift *Shift) sayJamOn(hasRevun bool) {
	var text string
	switch {
	case !shift.etherNoise:
		text = "Ретрансляторы выключены на замеры лаборатории: канала данных нет до рассвета. Голос по рации чистый."
	case hasRevun:
		text = "Эфир забит воем ревуна. Канал данных потерян: видна только своя половина, энергию и метки не передать."
	default:
		text = "Фон не спадает: ретранслятора нет, канал данных потерян."
	}
	shift.queueRadioMessage(RadioSystem, text, 0, RadioOpts{Level: "alert"})
}

// sayJamOff сообщает о восстановлении канала при спаде Фона или появлении рабочего ретранслятора.
func (shift *Shift) sayJamOff(relayHolds bool) {
	text := "Фон спал. Связь восстановлена, канал данных снова в строю."
	if relayHolds {
		text = "Ретранслятор держит канал. Связь восстановлена."
	}
	shift.queueRadioMessage(RadioSystem, text, 0, RadioOpts{})
}
