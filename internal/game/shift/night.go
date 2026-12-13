package shift

import (
	"slices"
	"time"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/posts"
)

const (
	calmSpawnThreshold = 4 * time.Second
	nightDuration      = game.NightSeconds * time.Second
	combatStep         = 50 * time.Millisecond
)

// nightAccelerated сообщает текущую скорость часов, в том числе сразу после выхода мутанта.
func (shift *Shift) nightAccelerated() bool {
	return shift.phase == game.PhaseNight && !shift.paused && len(shift.enemies) == 0 &&
		(len(shift.pendingSpawns) == 0 || shift.pendingSpawns[0].At-shift.nightElapsed > calmSpawnThreshold)
}

// tickNight расходует реальное время по участкам с постоянной скоростью часов.
// Выход мутанта и начало четырёхсекундного окна всегда обрабатываются на их границах.
func (shift *Shift) tickNight(remaining time.Duration) Update {
	update := Update{SnapshotChanged: true}
	coreBefore := shift.coreHP
	for remaining > 0 && shift.nightElapsed < nightDuration && shift.coreHP > 0 {
		dt, spent := shift.nextNightStep(remaining)
		remaining -= spent
		shift.nightElapsed += dt
		shift.advanceGameClock(dt)
		shift.stepCombat(dt, &update)
		if shift.coreHP > 0 && shift.nightElapsed < nightDuration {
			shift.spawnDueEnemies(&update)
			if shift.bot != nil {
				shift.recomputeVision()
				shift.runBotActions(&update)
				shift.scanBotNight()
				shift.appendRadio(&update)
			}
		}
	}
	if shift.coreHP < coreBefore {
		update.Events = append(update.Events, game.CoreHitEvent{})
	}
	var reports Update
	switch {
	case shift.coreHP == 0:
		shift.phase = game.PhaseEnd
		shift.pendingSpawns = nil
		reports = shift.reportUpdate()
	case shift.nightElapsed == nightDuration:
		reports = shift.finishNight()
	}
	for post, events := range reports.PostEvents {
		update.addPostEvents(post, events...)
	}
	return update
}

// nextNightStep ограничивает шаг рассветом, ближайшим выходом и интервалом боя.
func (shift *Shift) nextNightStep(remaining time.Duration) (dt, spent time.Duration) { //nolint:nonamedreturns // различаем игровое и реальное время
	limit := nightDuration - shift.nightElapsed
	if len(shift.enemies) != 0 {
		limit = min(limit, combatStep)
	}
	if shift.bot != nil {
		limit = shift.limitByBotTimers(limit)
		limit = min(limit, shift.bot.nextScan-shift.gameTime)
	}
	speed := int64(1)
	if shift.nightAccelerated() {
		speed = game.CalmSpeed
	}
	if len(shift.pendingSpawns) != 0 {
		until := shift.pendingSpawns[0].At - shift.nightElapsed
		if speed == game.CalmSpeed {
			until -= calmSpawnThreshold
		}
		limit = min(limit, until)
	}
	// Округление вверх сохраняет границу даже при дробной наносекунде реального времени.
	spent = min(remaining, time.Duration((int64(limit)+speed-1)/speed))
	return min(limit, time.Duration(int64(spent)*speed)), spent
}

// stepCombat продвигает вышедших мутантов, разрешает стрельбу и удаляет погибших.
func (shift *Shift) stepCombat(dt time.Duration, update *Update) {
	for _, building := range shift.buildings {
		building.Hit = max(0, building.Hit-dt)
	}
	for _, barricade := range shift.barricades {
		barricade.Hit = max(0, barricade.Hit-dt)
	}
	for _, enemy := range shift.enemies {
		if !enemy.Dead {
			shift.stepEnemy(enemy, dt, update)
		}
		if shift.coreHP == 0 {
			break
		}
	}
	if shift.coreHP > 0 {
		// После движения и атак могли измениться обзор и глушение.
		if len(shift.enemies) > 0 {
			shift.recomputeVision()
		}
		shift.stepTurrets(dt, update)
	}
	shift.enemies = slices.DeleteFunc(shift.enemies, func(enemy *enemies.Enemy) bool { return enemy.Dead })
}

// firstNightMessage запоминает ключ эталонной реплики или записи журнала.
func (shift *Shift) firstNightMessage(key string) bool {
	if _, seen := shift.nightMessages[key]; seen {
		return false
	}
	shift.nightMessages[key] = struct{}{}
	return true
}

// nightLog добавляет запись с текущим временем симуляции.
func (shift *Shift) nightLog(update *Update, text string, level game.LogLevel) {
	update.Events = append(update.Events, game.LogEvent{
		Night: shift.nightNumber, Time: shift.timeLabel(), Text: text, Level: level,
	})
}

// nightLogForPlayers формирует отдельную запись журнала для каждого игрока.
func (shift *Shift) nightLogForPlayers(update *Update, level game.LogLevel, text func(posts.Post) string) {
	for post, participant := range shift.participants {
		if participant.Bot {
			continue
		}
		update.addPostEvents(post, game.LogEvent{
			Night: shift.nightNumber, Time: shift.timeLabel(), Text: text(post), Level: level,
		})
	}
}
