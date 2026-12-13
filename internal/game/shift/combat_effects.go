package shift

import (
	"fmt"
	"math"
	"time"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

const (
	burstHitDuration   = 200 * time.Millisecond
	coreDamageRounding = 1e-9
)

// attackBarricade удерживает тушу у ворот, пока она атакует баррикаду.
func (shift *Shift) attackBarricade(enemy *enemies.Enemy, seconds float64, update *Update) bool {
	gate := enemy.BreachGate
	barricade := shift.barricades[gate]
	if barricade == nil {
		enemy.BreachGate = ""
		return false
	}
	barricade.HP = max(0, barricade.HP-enemies.GnawDamage(enemy.Type, seconds))
	barricade.Hit = buildings.HitDuration
	if barricade.HP == 0 {
		shift.breakBarricade(gate, update)
	}
	return true
}

// breakBarricade открывает ворота и сообщает о прорыве обоим постам.
func (shift *Shift) breakBarricade(gate grid.GateID, update *Update) {
	delete(shift.barricades, gate)
	cells := grid.GateCells[gate]
	cell := cells[len(cells)/2]
	center := cell.Center()
	update.Events = append(update.Events, game.FXEvent{FX: game.EffectBoom, X: center.X, Y: center.Y}, game.SoundEvent{Name: game.SoundDestroyed, X: &cell.X})
	name := grid.Gates[gate].Name
	shift.nightLog(update, fmt.Sprintf("Туша проломила баррикаду на воротах %s.", name), game.LogLevelAlert)
	shift.queueRadioMessage(game.RadioSystem, fmt.Sprintf("Баррикада %s проломлена. Ворота открыты.", name), 0, RadioOpts{NoLog: true})
}

// attackBuilding применяет результат атаки к постройкам и публикует последствия взрыва.
func (shift *Shift) attackBuilding(enemy *enemies.Enemy, target *buildings.Building, seconds float64, update *Update) {
	cell := grid.Cell{X: target.X, Y: target.Y}
	attack := enemies.AttackBuilding(enemy.Type, cell, seconds)
	if !attack.Burst {
		shift.damageBuilding(target, attack.Direct, buildings.HitDuration, update)
		return
	}

	enemy.Dead = true
	emitBurst(target.Center(), target.X, update)
	shift.nightLog(update, fmt.Sprintf("Нарыв лопнул у постройки «%s», %s.",
		buildings.Specs[target.Type].Name, grid.SquareName(target.X, target.Y)), game.LogLevelMinor)
	shift.damageBuilding(target, attack.Direct, burstHitDuration, update)
	for _, hit := range attack.Splash {
		if neighbor := shift.buildingAt(hit.Cell.X, hit.Cell.Y); neighbor != nil {
			shift.damageBuilding(neighbor, hit.Damage, burstHitDuration, update)
		}
	}
}

// damageBuilding публикует потерю, когда прочность достигает нуля.
func (shift *Shift) damageBuilding(building *buildings.Building, damage float64, hit time.Duration, update *Update) {
	destroyed := building.Damage(damage)
	building.Hit = hit
	if destroyed {
		shift.destroyBuilding(building, update)
	}
}

// destroyBuilding освобождает клетку, учитывает потерю в сводке и пишет в журнал каждого игрока.
func (shift *Shift) destroyBuilding(building *buildings.Building, update *Update) {
	shift.removeBuilding(building)
	if shift.bot != nil {
		shift.botOnLost(building)
	}
	square := grid.SquareName(building.X, building.Y)
	shift.stats.Lost = append(shift.stats.Lost, LostBuilding{Type: building.Type, Post: building.Post, Square: square})
	if building.Type == buildings.Turret {
		shift.stats.DeadTurrets = append(shift.stats.DeadTurrets, DeadTurret{Post: building.Post, Square: square, Kills: building.NightKills})
	}
	update.Events = append(update.Events, game.BuildingLostEvent{Building: *building}, game.SoundEvent{Name: game.SoundDestroyed, X: &building.X})
	shift.nightLogForPlayers(update, game.LogLevelAlert, func(viewer posts.Post) string {
		return fmt.Sprintf("Потеряна постройка: %s, %s.", buildingNameFor(building.Type, building.Post, viewer), square)
	})
}

// enemyReachedCore фиксирует первое попадание мутанта в ядро.
func (shift *Shift) enemyReachedCore(enemy *enemies.Enemy, update *Update) {
	shift.stats.CoreHits[enemy.Gate]++
	gate := grid.Gates[enemy.Gate].Name
	if burst := enemies.CoreBurst(enemy.Type); burst > 0 {
		enemy.Dead = true
		shift.damageCore(float64(burst))
		emitBurst(grid.Vec2{X: enemy.X, Y: enemy.Y}, grid.CoreX, update)
		shift.nightLog(update, fmt.Sprintf("Нарыв лопнул у ядра (ворота %s), −%d%%. Ядро %.0f%%.",
			gate, burst, math.Ceil(shift.coreHP)), game.LogLevelAlert)
	} else {
		enemy.AtCore = true
		shift.nightLog(update, fmt.Sprintf("%s у ядра (ворота %s), грызёт его. Ядро %.0f%%.",
			enemies.Specs[enemy.Type].Name, gate, math.Ceil(shift.coreHP)), game.LogLevelAlert)
	}
	if shift.firstNightMessage(fmt.Sprintf("core%d", shift.nightNumber)) {
		shift.queueRadioMessage(game.RadioSystem, fmt.Sprintf("Мутанты у ядра! Сбейте их турелями. Ядро %.0f%%",
			math.Ceil(shift.coreHP)), 0, RadioOpts{NoLog: true})
	}
}

// damageCore ограничивает урон оставшейся прочностью и учитывает погрешность дробного DPS.
func (shift *Shift) damageCore(damage float64) {
	before := shift.coreHP
	shift.coreHP = max(0, before-damage)
	if shift.coreHP < coreDamageRounding {
		shift.coreHP = 0
	}
	shift.stats.CoreDamage += before - shift.coreHP
}

// emitBurst отправляет эффект и звук взрыва нарыва.
func emitBurst(center grid.Vec2, x int, update *Update) {
	update.Events = append(update.Events, game.FXEvent{FX: game.EffectBurst, X: center.X, Y: center.Y}, game.SoundEvent{Name: game.SoundBurst, X: &x})
}
