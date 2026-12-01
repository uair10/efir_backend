package shift

import (
	"time"

	"github.com/uair10/efir_backend/internal/game"
)

// timeLabel возвращает подпись времени для журнала:
// ночью - "22:00", днём - "день", в остальных фазах - "-".
func (shift *Shift) timeLabel() string {
	switch shift.phase {
	case game.PhaseNight:
		return game.GameTime(shift.nightElapsed.Seconds())
	case game.PhaseDay:
		return "день"
	default:
		return "-"
	}
}

// advanceGameClock учитывает прошедшее игровое время для меток, Фона и отложенных реплик.
func (shift *Shift) advanceGameClock(dt time.Duration) {
	shift.gameTime += dt
}
