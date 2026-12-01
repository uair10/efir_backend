package shift

import "github.com/uair10/efir_backend/internal/game/enemies"

// planNight планирует следующую ночь с учётом направления предыдущего удара.
func (shift *Shift) planNight() {
	shift.nightPlan = enemies.PlanNight(shift.nightNumber, nightDuration, shift.nightPlan.MainGate, shift.random)
}

// randomIndex возвращает случайный индекс от нуля до length − 1.
func (shift *Shift) randomIndex(length int) int {
	return int(shift.random() * float64(length))
}
