package shift

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// Barricade - временное укрепление на воротах, ставится игроком.
type Barricade struct {
	Owner posts.Post    // кто поставил (один на игрока, переезжает между воротами)
	HP    float64       // текущая прочность
	MaxHP float64       // максимальная прочность
	Hit   time.Duration // таймер вспышки для клиента
}

// placeBarricade чинит укрепление на выбранных воротах или ставит новое.
func (shift *Shift) placeBarricade(post posts.Post, gate grid.GateID) Update {
	if shift.phase != game.PhaseDay && shift.phase != game.PhaseNight {
		return Update{}
	}
	info, ok := grid.Gates[gate]
	if !ok {
		return flashReply("Неизвестные ворота.")
	}
	if barricade := shift.barricades[gate]; barricade != nil {
		return shift.repairBarricade(post, gate, barricade)
	}
	if shift.energy[post] < game.BarricadeCost {
		return flashReply(fmt.Sprintf("Не хватает энергии: нужно %d ⚡.", game.BarricadeCost))
	}

	update := Update{SnapshotChanged: true}
	// Снимаем уже размещенную баррикаду
	for _, old := range grid.GateIDs {
		if barricade := shift.barricades[old]; barricade != nil && barricade.Owner == post {
			delete(shift.barricades, old)
			update.addPostEvents(post, game.LogEvent{
				Night: shift.nightNumber, Time: shift.timeLabel(),
				Text: fmt.Sprintf("Баррикаду с ворот %s перенесли.", grid.Gates[old].Name), Level: game.LogLevelMinor,
			})
			break
		}
	}
	shift.energy[post] -= game.BarricadeCost
	shift.barricades[gate] = &Barricade{Owner: post, HP: game.BarricadeHP, MaxHP: game.BarricadeHP}
	update.Events = append(update.Events, barricadeBuildSound(gate))
	shift.nightLog(&update, fmt.Sprintf("Баррикада: ворота %s закрыты.", info.Name), game.LogLevelMinor)
	if info.Post != post {
		neighbors := grid.NeighboringGates[gate]
		names := make([]string, 0, len(neighbors))
		for _, neighbor := range neighbors {
			names = append(names, grid.Gates[neighbor].Name)
		}
		shift.queueRadioMessage(game.RadioSystem, fmt.Sprintf("«%s» закрыл ваши ворота %s. Мутанты пойдут в обход через %s.",
			shift.participants[post].Callsign, info.Name, strings.Join(names, " и ")), 0, RadioOpts{Receiver: &info.Post})
	}
	if shift.bot != nil && post != shift.bot.post {
		shift.botOnBarricade(gate)
	}
	return update
}

// repairBarricade списывает энергию у ремонтирующего поста, сохраняя владельца.
func (shift *Shift) repairBarricade(post posts.Post, gate grid.GateID, barricade *Barricade) Update {
	name := grid.Gates[gate].Name
	cost := int(math.Ceil(game.BarricadeCost * (barricade.MaxHP - barricade.HP) / barricade.MaxHP))
	if cost == 0 {
		return flashReply(fmt.Sprintf("Ворота %s уже закрыты. Баррикада целая.", name))
	}
	if shift.energy[post] < cost {
		return flashReply(fmt.Sprintf("На ремонт баррикады нужно %d ⚡.", cost))
	}
	shift.energy[post] -= cost
	barricade.HP = barricade.MaxHP

	update := Update{SnapshotChanged: true, Events: []game.Event{barricadeBuildSound(gate)}}
	update.addPostEvents(post, game.LogEvent{
		Night: shift.nightNumber, Time: shift.timeLabel(),
		Text: fmt.Sprintf("Баррикада %s починена (%d ⚡).", name, cost), Level: game.LogLevelMinor,
	})
	return update
}

// barricadeBuildSound привязывает звук установки или ремонта к центру ворот.
func barricadeBuildSound(gate grid.GateID) game.SoundEvent {
	cells := grid.GateCells[gate]
	x := cells[len(cells)/2].X
	return game.SoundEvent{Name: game.SoundBuild, X: &x}
}

// removeBarricade убирает свою баррикаду с ворот и возвращает половину
// стоимости пропорционально остатку прочности.
func (shift *Shift) removeBarricade(from posts.Post, gate grid.GateID) Update {
	br := shift.barricades[gate]
	if br == nil || (shift.phase != game.PhaseDay && shift.phase != game.PhaseNight) {
		return Update{}
	}
	if br.Owner != from {
		return flashReply("Разобрать можно только свою баррикаду.")
	}

	refund := int(float64(game.BarricadeCost/salvageDivisor) * br.HP / br.MaxHP)
	delete(shift.barricades, gate)
	shift.energy[from] += refund

	return Update{
		SnapshotChanged: true,
		Reply: []game.Event{game.FlashEvent{
			Text: fmt.Sprintf("Баррикада %s разобрана, возврат %d ⚡.", grid.Gates[gate].Name, refund),
		}},
		Events: []game.Event{
			game.LogEvent{
				Night: shift.nightNumber,
				Time:  shift.timeLabel(),
				Text:  fmt.Sprintf("Разобрана баррикада, ворота %s открыты.", grid.Gates[gate].Name),
				Level: game.LogLevelMinor,
			},
		},
	}
}
