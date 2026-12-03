// Package shift управляет состоянием смены и порядком применения игровых правил.
package shift

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
)

const (
	lobbyCountdown = 3 * time.Second
)

// Ошибки, связанные со сменой.
var (
	ErrPostTaken          = errors.New("channel is full")
	ErrCallsignTaken      = errors.New("callsign taken")
	ErrCallsignLocked     = errors.New("callsign locked")
	ErrPartnerMissing     = errors.New("partner missing")
	ErrInvalidCallsign    = errors.New("invalid callsign")
	ErrWrongPhase         = errors.New("command not allowed in this phase")
	ErrInvalidPlayer      = errors.New("post has no human player")
	ErrUnsupportedCommand = errors.New("command is not implemented")
	ErrNotBuildable       = errors.New("building type can't be built manually")
)

// UnknownBuildingError сообщает о неизвестном типе постройки.
type UnknownBuildingError struct{ Type buildings.Type }

func (e UnknownBuildingError) Error() string {
	return fmt.Sprintf("unknown building type: %q", e.Type)
}

// Participant - состояние игрока на посту. Shift возвращает его копию.
type Participant struct {
	Callsign  game.Callsign
	Ready     bool
	Bot       bool
	Connected bool
}

// Update описывает изменения, которые нужно показать игрокам.
// Reply предназначен отправителю команды, Events - всем игрокам,
// PostEvents - только указанным постам.
type Update struct {
	LobbyChanged    bool
	SnapshotChanged bool
	Events          []game.Event
	Reply           []game.Event
	PostEvents      map[game.Post][]game.Event
}

// addPostEvents сохраняет порядок событий для получателя в пределах такта.
func (update *Update) addPostEvents(post game.Post, events ...game.Event) {
	if update.PostEvents == nil {
		update.PostEvents = make(map[game.Post][]game.Event)
	}
	update.PostEvents[post] = append(update.PostEvents[post], events...)
}

// Shift хранит правила и состояние одного экземпляра игры с момента создания лобби.
// Владелец вызывает методы последовательно и передаёт прошедшее время в Tick.
type Shift struct {
	mode         game.Mode                 // Режим игры.
	participants map[game.Post]Participant // Участники по постам.

	phase               game.Phase                  // Текущий этап смены
	countdown           time.Duration               // Остаток отсчета перед началом смены
	briefed             []game.Post                 // Посты, подтвердившие инструктаж
	dayRemaining        time.Duration               // Остаток текущего дня
	nightElapsed        time.Duration               // Сколько длится текущая ночь
	paused              bool                        // Игровое время стоит: пауза одиночной смены или пропавший напарник
	energy              map[game.Post]int           // Запас энергии каждого поста
	nightNumber         int                         // Номер текущей ночи; 1 после инструктажа, растёт после каждой сводки.
	buildings           map[int]*buildings.Building // Постройки по индексу клетки
	barricades          map[grid.GateID]*Barricade  // Баррикады по ворота; одна баррикада на игрока
	enemies             []*enemies.Enemy            // Живые и мертвые мутанты текущей ночи
	visibility          map[game.Post][]uint8       // Обзор каждого поста по клеткам
	pathfinding         grid.Pathfinding            // Занятость клеток и кэш полей путей.
	random              func() float64              // Источник случайных чисел в диапазоне [0, 1).
	nightPlan           enemies.Plan                // Дневной прогноз волны и ворот.
	pendingSpawns       []enemies.Spawn             // Необработанные выходы по времени ночи.
	nightMessages       map[string]struct{}         // Ключи разовых сообщений текущей ночи.
	nextEnemyID         int                         // Последний выданный идентификатор мутанта.
	coreHP              float64                     // Остаток прочности ядра в процентах.
	shaft               *Shaft                      // Шахта лаборатории, пока стоит
	channelJammed       bool                        // Канал данных потерян: не проходят энергия, метки и просьбы
	coreJammed          bool                        // Радар ядра ослеплен ревуном рядом с ядром
	etherNoise          bool                        // В эфире вой ревуна или Фон: голос искажается, канал данных глушится
	hadRevun            bool                        // В эфире был ревун в прошлом такте; ловим момент, когда вой стих
	radioSilence        bool                        // "Тишина в эфире": канал данных выключен на ночь намеренно
	fonUntil            time.Duration               // До какого момента держится Фон после гибели последнего ревуна
	fonShield           int                         // Заряды установки лаборатории: гасят Фон сразу за ревуном
	gameTime            time.Duration               // Общее игровое время смены, включая ускоренные такты ночи.
	fuelStock           int                         // Количество топлива на складе
	fuelTank            map[game.Post]int           // Топливо в баке дизеля каждого поста, в канистрах
	queuedRadioMessages []QueuedRadioMessage        // Реплики эфира, ждущие своего времени
	stats               NightStats                  // Накопительная сводка текущей ночи для отчета на рассвете
	pings               []Ping                      // Метки на карте
	energyRequests      []game.EnergyRequest        // Запросы на получение энергии от одного поста к другому
	squarePings         []SquarePing                // Подсветки квадратов на карте
}

// New занимает западный пост хостом, а в одиночной смене восточный пост ботом.
func New(mode game.Mode) *Shift {
	//nolint:gosec // фиксированный сид для воспроизводимой симуляции
	return NewWithRandom(mode, rand.New(rand.NewPCG(0, 0)).Float64)
}

// NewWithRandom создаёт смену с генератором, которым затем владеет только смена.
func NewWithRandom(mode game.Mode, random func() float64) *Shift {
	shift := &Shift{
		mode:         mode,
		random:       random,
		coreHP:       game.InitialCoreHP,
		phase:        game.PhaseLobby,
		participants: map[game.Post]Participant{game.PostWest: {Callsign: game.CallsignFirst}},
		visibility: map[game.Post][]uint8{
			game.PostWest: make([]uint8, grid.Cols*grid.Rows),
			game.PostEast: make([]uint8, grid.Cols*grid.Rows),
		},
		fuelStock: game.FuelStock,
		stats:     newNightStats(),
	}
	if mode == game.ModeSolo {
		shift.participants[game.PostEast] = Participant{Callsign: game.CallsignSecond, Bot: true, Ready: true, Connected: true}
	}
	return shift
}

// Mode возвращает режим смены.
func (shift *Shift) Mode() game.Mode { return shift.mode }

// Phase возвращает текущий этап смены.
func (shift *Shift) Phase() game.Phase { return shift.phase }

// Started сообщает, что смена дошла до инструктажа или более поздней фазы.
func (shift *Shift) Started() bool {
	switch shift.phase {
	case game.PhaseBriefing, game.PhaseDay, game.PhaseNight, game.PhaseReport, game.PhaseEnd:
		return true
	default:
		return false
	}
}

// Participant возвращает состояние поста и признак того, что он занят.
func (shift *Shift) Participant(post game.Post) (Participant, bool) {
	p, ok := shift.participants[post]
	return p, ok
}

// JoinGuest занимает восточный пост со свободным позывным.
func (shift *Shift) JoinGuest() (game.Callsign, error) {
	if _, occupied := shift.participants[game.PostEast]; occupied {
		return "", ErrPostTaken
	}
	cs, ok := game.FirstFreeCallsign(shift.participants[game.PostWest].Callsign)
	if !ok {
		return "", ErrPostTaken
	}
	shift.participants[game.PostEast] = Participant{Callsign: cs}
	return cs, nil
}

// SetConnected обновляет доступность поста для отсчёта перед стартом.
func (shift *Shift) SetConnected(post game.Post, connected bool) {
	if p, ok := shift.participants[post]; ok && !p.Bot {
		p.Connected = connected
		shift.participants[post] = p
		shift.reconcileLobby()
	}
}

// Leave освобождает пост при штатном уходе игрока.
func (shift *Shift) Leave(post game.Post) {
	if p, ok := shift.participants[post]; ok && !p.Bot {
		delete(shift.participants, post)
		shift.briefed = slices.DeleteFunc(shift.briefed, func(p game.Post) bool { return p == post })
		shift.reconcileLobby()
	}
}

// ReconnectExpired освобождает пост в лобби или ставит начавшуюся смену на паузу.
func (shift *Shift) ReconnectExpired(post game.Post) Update {
	if !shift.Started() {
		shift.Leave(post)
		return Update{LobbyChanged: true}
	}
	shift.paused = true
	return Update{
		SnapshotChanged: true,
		Events:          []game.Event{game.RadioEvent{From: game.RadioSystem, Text: "Напарник пропал из эфира"}},
	}
}

// Apply проверяет команду от человека на посту и применяет правила текущей фазы.
func (shift *Shift) Apply(from game.Post, cmd game.Command) (Update, error) {
	update, err := shift.handleCommand(from, cmd)
	if err != nil {
		return update, err
	}
	shift.appendRadio(&update)
	return update, nil
}

// Tick продвигает таймер текущей фазы. Переход открывает следующую фазу
// с её собственным таймером. Во время паузы игровое время стоит.
func (shift *Shift) Tick(dt time.Duration) Update {
	if dt <= 0 || shift.paused {
		return Update{}
	}
	if shift.phase != game.PhaseNight {
		shift.advanceGameClock(dt)
	}
	var update Update
	switch shift.phase {
	case game.PhaseStarting:
		before := shift.CountdownSeconds()
		shift.countdown = max(0, shift.countdown-dt)
		if shift.countdown == 0 {
			shift.beginBriefing()
			update.LobbyChanged = true
			update.SnapshotChanged = true
		} else {
			update.LobbyChanged = shift.CountdownSeconds() != before
		}
		return update
	case game.PhaseDay:
		shift.dayRemaining = max(0, shift.dayRemaining-dt)
		if shift.dayRemaining == 0 {
			update = shift.startNight(true)
		} else {
			update.SnapshotChanged = true
		}
	case game.PhaseNight:
		update = shift.tickNight(dt)
	case game.PhaseReport:
		update.SnapshotChanged = shift.fonUntil > shift.gameTime-dt && shift.fonUntil <= shift.gameTime
	default:
		return Update{}
	}
	shift.recomputeVision()

	shift.appendRadio(&update)
	shift.expireMapMarkers(&update)

	return update
}

// CountdownSeconds округляет оставшееся время до старта вверх до целой секунды.
func (shift *Shift) CountdownSeconds() int {
	return int((shift.countdown + time.Second - 1) / time.Second)
}

// handleCommand применяет команду по типу.
func (shift *Shift) handleCommand(from game.Post, cmd game.Command) (Update, error) {
	if shift.phase == game.PhaseEnd {
		return Update{}, nil
	}
	p, ok := shift.participants[from]
	if p.Bot {
		return Update{}, nil
	}
	if !ok {
		return Update{}, ErrInvalidPlayer
	}
	return shift.dispatchCommand(from, p, cmd)
}

// dispatchCommand направляет команду уже проверенного участника к правилам смены.
func (shift *Shift) dispatchCommand(from game.Post, p Participant, cmd game.Command) (Update, error) {
	switch cmd := cmd.(type) {
	case game.SetCallsign:
		return shift.setCallsign(from, p, cmd.Callsign)
	case game.SetReady:
		return shift.setReady(from, p, cmd.Ready)
	case game.CompleteBriefing:
		return shift.completeBriefing(from), nil
	case game.StartNight:
		return shift.requestNight(from), nil
	case game.StartNextDay:
		return shift.startNextDay(from), nil
	case game.SetPaused:
		return shift.setPaused(cmd.Paused), nil
	case game.Build:
		return shift.placeBuilding(from, cmd.BuildingType, cmd.X, cmd.Y), nil
	case game.Demolish:
		return shift.demolishBuilding(from, cmd.X, cmd.Y), nil
	case game.PlaceBarricade:
		return shift.placeBarricade(from, cmd.Gate), nil
	case game.RemoveBarricade:
		return shift.removeBarricade(from, cmd.Gate), nil
	case game.PlaceMapMarker:
		return shift.placeMapMarker(from, cmd.X, cmd.Y), nil
	case game.RequestSupport:
		return shift.requestSupport(from, cmd.Square), nil
	case game.FulfillEnergyRequest:
		return shift.fulfillEnergyRequest(from, cmd.RequestID), nil
	case game.ScoutGate, game.RefuelDiesel, game.VoteOnRequest, game.Voice:
		return Update{}, ErrUnsupportedCommand
	}
	return Update{}, ErrUnsupportedCommand
}
