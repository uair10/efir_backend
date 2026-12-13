package shift

import (
	"fmt"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// refuelDiesel применяет общие ограничения склада и бака для человека и бота.
func (shift *Shift) refuelDiesel(post posts.Post) Update {
	if shift.phase != game.PhaseDay {
		return flashReply("Заправлять дизель можно только днём.")
	}
	cell := buildings.DieselPos[post]
	if shift.buildingAt(cell.X, cell.Y) == nil {
		return flashReply("Дизель сломан.")
	}
	if shift.fuelTank[post] >= game.TankMax {
		return flashReply(fmt.Sprintf("В баке уже %d канистры: больше за ночь не сжечь.", game.TankMax))
	}
	if shift.fuelStock <= 0 {
		return flashReply("Склад пуст: топлива больше нет.")
	}
	shift.fuelStock--
	shift.fuelTank[post]++
	update := Update{SnapshotChanged: true}
	shift.nightLogForPlayers(&update, game.LogLevelMinor, func(viewer posts.Post) string {
		subject := "Напарник залил"
		if viewer == post {
			subject = "Вы залили"
		}
		return fmt.Sprintf("%s канистру: в баке %d, на складе %d.", subject, shift.fuelTank[post], shift.fuelStock)
	})
	if !shift.participants[post].Bot {
		update.Reply = []game.Event{game.FlashEvent{Text: fmt.Sprintf("Канистра в баке: %d из %d. На складе %d.",
			shift.fuelTank[post], game.TankMax, shift.fuelStock)}}
		update.addPostEvents(post, game.SoundEvent{Name: game.SoundBuild, X: &cell.X, Mine: true})
	}
	return update
}

// botFuelUp заправляет дизель бота к предстоящей ночи, оставляя на складе
// хотя бы по канистре игроку на каждую оставшуюся ночь.
func (shift *Shift) botFuelUp(update *Update) {
	if shift.phase != game.PhaseDay {
		return
	}
	want := 1
	if shift.nightNumber >= game.Nights-1 {
		want = 2
	}
	reserve := game.Nights - shift.nightNumber + 1
	took := 0
	for took < want && shift.fuelStock > reserve {
		refueled := shift.refuelDiesel(shift.bot.post)
		if !refueled.SnapshotChanged {
			break
		}
		update.merge(refueled)
		took++
	}
	switch {
	case took > 0:
		unit := "канистры"
		if took == 1 {
			unit = "канистру"
		}
		shift.botSay(fmt.Sprintf("Залил в дизель: %d %s. На складе %d.", took, unit, shift.fuelStock), 0, radioEffects{})
	case shift.fuelStock <= reserve:
		shift.botSay(fmt.Sprintf("Дизель не заправляю: на складе %d, оставляю тебе.", shift.fuelStock), 0, radioEffects{})
	}
}
