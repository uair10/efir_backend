package shift

import (
	"fmt"
	"slices"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// flashReply - приватная подсказка только отправителю команды.
func flashReply(text string) Update {
	return Update{Reply: []game.Event{game.FlashEvent{Text: text}}}
}

// requireDataChannel проверяет, что канал данных доступен. Если канал
// заглушён или выключен на замеры, возвращает готовый Update
// с подсказкой и true; иначе false.
//
// subject - что именно не передать: метку, просьбу о помощи, энергию.
func (shift *Shift) requireDataChannel(message string) (Update, bool) {
	if !shift.channelJammed {
		return Update{}, false
	}
	why := "выключен на замеры"
	if shift.etherNoise {
		why = "заглушен"
	}
	return flashReply(fmt.Sprintf(
		"Канал данных %s: %s не передать. Скажите голосом (V).", why, message,
	)), true
}

// placeMapMarker ставит метку на карте. Метка живёт pingsLife секунд,
// видна обоим и передаётся по каналу данных.
func (shift *Shift) placeMapMarker(from posts.Post, x, y float64) Update {
	if !(x >= 0 && x < grid.Cols && y >= 0 && y < grid.Rows) {
		return Update{}
	}
	if shift.phase != game.PhaseDay && shift.phase != game.PhaseNight {
		return Update{}
	}
	if update, down := shift.requireDataChannel("метку"); down {
		if shift.bot != nil {
			shift.botSay("ш-ш… не вижу метку… повтори…", botReplyDelay, radioEffects{})
		}
		return update
	}

	const cellCenterOffset = 0.5
	shift.pings = append(shift.pings, Ping{
		X:     x + cellCenterOffset,
		Y:     y + cellCenterOffset,
		From:  from,
		Until: shift.gameTime + pingsLife,
	})
	shift.sayPost(from, fmt.Sprintf("Метка: %s.", grid.SquareName(int(x), int(y))), 0, RadioOpts{})
	if shift.bot != nil {
		shift.botOnPing(x, y)
	}
	return Update{SnapshotChanged: true}
}

// requestSupport подсвечивает квадрат "нужна помощь". Живёт 8 секунд,
// видна обоим, передаётся по каналу данных.
func (shift *Shift) requestSupport(from posts.Post, square string) Update {
	if !grid.IsSquareName(square) {
		return Update{}
	}
	if shift.phase != game.PhaseDay && shift.phase != game.PhaseNight {
		return Update{}
	}
	if update, down := shift.requireDataChannel("просьбу о помощи"); down {
		if shift.bot != nil {
			shift.botSay("ш-ш… где?.. не слышу… повтори…", botReplyDelay, radioEffects{})
		}
		return update
	}

	shift.squarePings = append(shift.squarePings, SquarePing{
		Square: square,
		From:   from,
		Until:  shift.gameTime + squarePingLife,
	})
	shift.sayPost(from, fmt.Sprintf("Нужна помощь в %s!", square), 0, RadioOpts{})
	if shift.bot != nil {
		shift.botOnHelp(square)
	}
	return Update{SnapshotChanged: true}
}

// fulfillEnergyRequest передаёт энергию по адресной просьбе.
// Просьба адресована конкретному посту (r.To == from), её ID пришёл от клиента.
func (shift *Shift) fulfillEnergyRequest(from posts.Post, requestID int) Update {
	idx := -1
	for i, r := range shift.energyRequests {
		if r.ID == requestID && r.To == from {
			idx = i
			break
		}
	}
	if idx < 0 {
		return Update{} // просьба уже исполнена или не наша
	}
	if update, down := shift.requireDataChannel("энергию"); down {
		return update
	}

	req := shift.energyRequests[idx]
	if shift.energy[from] < req.Cost {
		return flashReply(fmt.Sprintf("Не хватает энергии: нужно %d ⚡.", req.Cost))
	}

	shift.energy[from] -= req.Cost
	shift.energy[req.From] += req.Cost
	shift.energyRequests = slices.Delete(shift.energyRequests, idx, idx+1)
	shift.sayPost(from, fmt.Sprintf("Отправил %d ⚡.", req.Cost), 0, RadioOpts{})
	if shift.bot != nil && req.From == shift.bot.post {
		if cell, ok := shift.bot.lossCells[req.ID]; ok {
			delete(shift.bot.lossCells, req.ID)
			shift.botOnGift(req, cell)
		}
	}
	return Update{SnapshotChanged: true}
}
