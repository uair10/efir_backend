package shift

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// completeBriefing отмечает инструктаж на посту и открывает день после подтверждения всеми игроками.
func (shift *Shift) completeBriefing(from posts.Post) Update {
	if shift.phase != game.PhaseBriefing || shift.paused {
		return Update{}
	}
	if slices.Contains(shift.briefed, from) {
		return Update{}
	}
	shift.briefed = append(shift.briefed, from)
	// В одиночной смене достаточно хоста. В кооперативе ждём обоих людей,
	// включая напарника, который временно потерял связь.
	update := Update{SnapshotChanged: true}
	if len(shift.briefed) == 2 || shift.mode == game.ModeSolo {
		shift.phase = game.PhaseDay
		shift.planNight()
		shift.briefed = nil
		update.Events = []game.Event{game.RadioEvent{From: game.RadioSystem, Text: "Терминал ПТ-7 запущен. Связь на канале установлена."}}
	}
	return update
}

// requestNight проверяет, что досрочный отбой объявляет хост в дневной фазе.
func (shift *Shift) requestNight(from posts.Post) Update {
	if shift.phase != game.PhaseDay || shift.paused {
		return Update{}
	}
	if from != posts.PostWest {
		return Update{Reply: []game.Event{game.FlashEvent{Text: fmt.Sprintf(
			"Ночь начинает хост, «%s». Скажите ему голосом (V).", shift.participants[posts.PostWest].Callsign,
		)}}}
	}
	return shift.startNight(false)
}

// startNextDay открывает следующий день после сводки по команде хоста.
func (shift *Shift) startNextDay(from posts.Post) Update {
	if shift.phase != game.PhaseReport || shift.paused {
		return Update{}
	}
	if from != posts.PostWest {
		return Update{Reply: []game.Event{game.FlashEvent{Text: fmt.Sprintf(
			"Следующий день начинает хост, «%s».", shift.participants[posts.PostWest].Callsign,
		)}}}
	}
	shift.resetScouting()
	shift.nightNumber++
	shift.phase = game.PhaseDay
	shift.planNight()
	shift.dayRemaining = game.DayLen * time.Second
	shift.nightElapsed = 0
	return Update{SnapshotChanged: true}
}

// setPaused меняет состояние часов только ночью в одиночной смене.
func (shift *Shift) setPaused(paused bool) Update {
	if shift.phase != game.PhaseNight {
		return Update{}
	}
	if shift.mode != game.ModeSolo {
		return Update{Reply: []game.Event{game.FlashEvent{Text: "В смене с напарником пауза недоступна."}}}
	}
	if shift.paused == paused {
		return Update{}
	}
	shift.paused = paused
	return Update{SnapshotChanged: true}
}

// earlyBonus возвращает бонус энергии за полные интервалы оставшегося дневного времени.
func (shift *Shift) earlyBonus() int {
	return int(shift.dayRemaining / (game.EarlyRate * time.Second))
}

// startNight обслуживает оба способа перехода в ночь. Бонус вычисляется
// до сброса таймера и начисляется только игрокам-людям.
func (shift *Shift) startNight(automatic bool) Update {
	const maxStartEvents = 3
	update := Update{SnapshotChanged: true}
	shift.finishScoutDrones(&update)
	events := make([]game.Event, 0, maxStartEvents)
	if automatic {
		events = append(events, game.SoundEvent{Name: game.SoundCountFinal},
			game.RadioEvent{From: game.RadioSystem, Text: "Время вышло. Бункер переведён в ночной режим."})
	} else {
		bonus := shift.earlyBonus()
		for post, p := range shift.participants {
			if !p.Bot {
				shift.energy[post] += bonus
			}
		}
		events = append(events, game.RadioEvent{From: game.RadioSystem, Text: fmt.Sprintf(
			"Ночь раньше срока: некритичные системы бункера отключены досрочно, в ядро ушло +%d ⚡.", bonus,
		)})
	}
	shift.phase = game.PhaseNight
	shift.dayRemaining = 0
	shift.nightElapsed = 0
	shift.pendingSpawns = slices.Clone(shift.nightPlan.Spawns)
	shift.nightMessages = make(map[string]struct{})
	shift.stats = newNightStats()
	for _, building := range shift.buildings {
		building.NightKills = 0
	}
	events = append(events, game.RadioEvent{From: game.RadioSystem, Text: fmt.Sprintf(
		"Ночь %d, 22:00. До рассвета семь часов. Отметок в эфире: %d.", shift.nightNumber, len(shift.pendingSpawns),
	)})
	update.Events = append(update.Events, events...)
	return update
}

// finishNight начисляет энергию обоим постам до формирования сводки.
// Седьмая ночь сразу завершает смену и выдаёт только финальную сводку.
func (shift *Shift) finishNight() Update {
	// Зафиксировать живых ревунов перед уходом мутантов, чтобы Фон начался на рассвете.
	shift.updateFon(shift.liveRevuns())
	shift.stats.Retreated = len(shift.enemies)
	shift.enemies = nil
	shift.pendingSpawns = nil
	shift.updateFon(nil)
	for post := range shift.energy {
		shift.energy[post] += game.DawnGain
		shift.stats.Gain[post] = game.DawnGain
	}
	shift.phase = game.PhaseReport
	if shift.nightNumber == game.Nights {
		shift.phase = game.PhaseEnd
	}

	return shift.reportUpdate()
}

// reportUpdate готовит персональную сводку для каждого игрока.
func (shift *Shift) reportUpdate() Update {
	update := Update{SnapshotChanged: true, PostEvents: make(map[posts.Post][]game.Event)}
	for post := range shift.participants {
		if report, ok := shift.Report(post); ok {
			update.PostEvents[post] = []game.Event{report}
		}
	}
	return update
}

// Report возвращает сводку для данного игрока в фазе сводки или в конце смены.
// Канал также использует её при восстановлении соединения.
func (shift *Shift) Report(viewer posts.Post) (game.ReportEvent, bool) {
	if p, ok := shift.participants[viewer]; !ok || p.Bot {
		return game.ReportEvent{}, false
	}
	switch shift.phase {
	case game.PhaseReport:
		next := "[ К КАРТЕ ]"
		if viewer == posts.PostWest {
			next = fmt.Sprintf("[ ДЕНЬ %d ]", shift.nightNumber+1)
		}
		return game.ReportEvent{Title: fmt.Sprintf("СВОДКА · НОЧЬ %d", shift.nightNumber), Next: next}, true
	case game.PhaseEnd:
		if shift.coreHP == 0 {
			return game.ReportEvent{
				Title: "МАЯК ПОГАС",
				Text:  fmt.Sprintf("Ядро погасло на ночи %d в %s. Колонна прошла мимо.", shift.nightNumber, game.GameTime(shift.nightElapsed.Seconds())),
				Next:  "[ НОВАЯ СМЕНА ]",
				Final: true,
			}, true
		}
		return game.ReportEvent{
			Title: "КОЛОННА ВЫШЛА НА МАЯК",
			Text:  fmt.Sprintf("Семь ночей позади. Колонна видит маяк, эвакуация началась. Ядро: %d%%.", int(math.Ceil(shift.coreHP))),
			Next:  "[ НОВАЯ СМЕНА ]",
			Final: true,
		}, true
	default:
		return game.ReportEvent{}, false
	}
}
