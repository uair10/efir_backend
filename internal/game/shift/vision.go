package shift

import (
	"time"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

const fonShieldRadioDelay = 400 * time.Millisecond

const (
	coreVision = 4.5
	// Фон держится после гибели последнего ревуна, пока его не заглушит работающий ретранслятор.
	fonAfter = 20 * time.Second
)

// activateFonShield срабатывает, когда последний ревун исчез, а у бункера
// есть заряд установки лаборатории. Гасит Фон сразу, не дожидаясь FonAfter.
func (shift *Shift) activateFonShield() {
	if shift.fonShield <= 0 || shift.phase != game.PhaseNight {
		return
	}
	shift.fonShield--
	shift.fonUntil = shift.gameTime
	shift.queueRadioMessage(game.RadioSystem, "Установка лаборатории сработала: Фон спал сразу за ревуном.", fonShieldRadioDelay, RadioOpts{})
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

const (
	hiddenCell     = '0'
	ownCell        = '1'
	mateCell       = '2'
	jammedMateCell = '3'
)

// visionAt отличает потерю обзора напарника от клетки вне обоих обзоров.
func (shift *Shift) visionAt(post posts.Post, index int) byte {
	if shift.visibility[post][index] != 0 {
		return ownCell
	}
	if shift.visibility[posts.OtherPost(post)][index] == 0 {
		return hiddenCell
	}
	if shift.channelJammed {
		return jammedMateCell
	}
	return mateCell
}

// seesCell учитывает потерю общего обзора при глушении канала данных.
func (shift *Shift) seesCell(post posts.Post, index int) bool {
	cell := shift.visionAt(post, index)
	return cell == ownCell || cell == mateCell
}

// liveRevuns возвращает живых ревунов.
func (shift *Shift) liveRevuns() []*enemies.Enemy {
	revuns := make([]*enemies.Enemy, 0, len(shift.enemies))
	for _, enemy := range shift.enemies {
		if enemy.Type == enemies.Revun && !enemy.Dead {
			revuns = append(revuns, enemy)
		}
	}
	return revuns
}

// isCoreJammed сообщает, ослеплён ли радар ядра: ревун в радиусе глушения.
func isCoreJammed(revuns []*enemies.Enemy) bool {
	for _, enemy := range revuns {
		if enemy.Jams(grid.Vec2{X: grid.CoreX, Y: grid.CoreY}) {
			return true
		}
	}
	return false
}

// resetVision очищает обзор постов и заново рисует круг ядра, если оно не заглушено.
func (shift *Shift) resetVision() {
	for _, post := range []posts.Post{posts.PostWest, posts.PostEast} {
		v := shift.visibility[post]
		for i := range v {
			v[i] = 0
		}
		if !shift.coreJammed {
			grid.FillCircle(v, grid.CoreX, grid.CoreY, coreVision)
		}
	}
}

// markRadars пересчитывает глушение радаров и ретрансляторов и рисует их обзор.
func (shift *Shift) markRadars(revuns []*enemies.Enemy) {
	for _, building := range shift.buildings {
		if building.Type != buildings.Radar && building.Type != buildings.Relay {
			continue
		}
		building.Jammed = buildingJammed(building, revuns)
		if building.Type == buildings.Radar && !building.Jammed {
			center := building.Center()
			grid.FillCircle(shift.visibility[building.Post], center.X, center.Y, buildings.RadarVision)
		}
	}
}

// buildingJammed сообщает, попадает ли постройка в радиус глушения любого ревуна.
func buildingJammed(building *buildings.Building, revuns []*enemies.Enemy) bool {
	center := building.Center()
	for _, enemy := range revuns {
		if enemy.Jams(center) {
			return true
		}
	}
	return false
}

// updateFon обновляет срок Фона и ловит момент, когда последний ревун стих.
func (shift *Shift) updateFon(revuns []*enemies.Enemy) {
	if len(revuns) > 0 {
		shift.hadRevun = true
		return
	}
	if shift.hadRevun {
		shift.hadRevun = false
		shift.fonUntil = shift.gameTime + fonAfter
		shift.activateFonShield()
	}
}

// hasWorkingRelay сообщает, есть ли ретранслятор, не заглушённый ревуном.
func (shift *Shift) hasWorkingRelay() bool {
	for _, building := range shift.buildings {
		if building.Type == buildings.Relay && !building.Jammed {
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
	shift.queueRadioMessage(game.RadioSystem, text, 0, RadioOpts{Level: game.LogLevelAlert})
}

// sayJamOff сообщает о восстановлении канала при спаде Фона или появлении рабочего ретранслятора.
func (shift *Shift) sayJamOff(relayHolds bool) {
	text := "Фон спал. Связь восстановлена, канал данных снова в строю."
	if relayHolds {
		text = "Ретранслятор держит канал. Связь восстановлена."
	}
	shift.queueRadioMessage(game.RadioSystem, text, 0, RadioOpts{})
}
