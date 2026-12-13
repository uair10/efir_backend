package shift

import (
	"time"
)

// tickDay разбивает длинный такт по срокам поручений и возвращения дронов.
// Дрон, запущенный в конце шага, начинает полёт со следующего шага.
func (shift *Shift) tickDay(dt time.Duration) Update {
	update := Update{SnapshotChanged: true}
	remaining := min(dt, shift.dayRemaining)
	for remaining > 0 {
		step := remaining
		if shift.bot != nil {
			step = shift.limitByBotTimers(step)
		}
		for _, drone := range shift.drones {
			if !drone.finished {
				step = min(step, droneFlightDuration-drone.elapsed)
			}
		}
		remaining -= step
		shift.dayRemaining -= step
		shift.advanceGameClock(step)
		shift.recomputeVision()
		shift.tickScoutDrones(step, &update)
		if shift.bot != nil {
			shift.runBotActions(&update)
		}
		shift.appendRadio(&update)
	}
	if shift.dayRemaining == 0 {
		update.merge(shift.startNight(true))
	}
	return update
}

// limitByBotTimers сохраняет момент выполнения поручения и проверки Фона
// при доставке реплики даже при ускорении игровой ночи.
func (shift *Shift) limitByBotTimers(limit time.Duration) time.Duration {
	if actions := shift.bot.actions; len(actions) > 0 && actions[0].at > shift.gameTime {
		limit = min(limit, actions[0].at-shift.gameTime)
	}
	for _, msg := range shift.queuedRadioMessages {
		if msg.At > shift.gameTime {
			limit = min(limit, msg.At-shift.gameTime)
		}
	}
	// Фон может спасть между репликами и поручениями.
	if shift.fonUntil > shift.gameTime {
		limit = min(limit, shift.fonUntil-shift.gameTime)
	}
	return limit
}
