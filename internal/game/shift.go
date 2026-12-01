package game

import (
	"errors"
	"fmt"
	"slices"
	"time"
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
type UnknownBuildingError struct{ Type BuildingType }

func (e UnknownBuildingError) Error() string {
	return fmt.Sprintf("unknown building type: %q", e.Type)
}

// Participant - состояние игрока на посту. Shift возвращает его копию.
type Participant struct {
	Callsign  Callsign
	Ready     bool
	Bot       bool
	Connected bool
}

// ShiftUpdate описывает изменения, которые нужно показать игрокам.
// Reply предназначен отправителю команды, Events - всем игрокам,
// PostEvents - только указанным постам.
type ShiftUpdate struct {
	LobbyChanged    bool
	SnapshotChanged bool
	Events          []Event
	Reply           []Event
	PostEvents      map[Post][]Event
}

// Shift хранит правила и состояние одного экземпляра игры с момента создания лобби.
// Владелец вызывает методы последовательно и передаёт прошедшее время в Tick.
type Shift struct {
	mode         Mode
	participants map[Post]Participant

	phase               Phase                 // Текущий этап смены
	countdown           time.Duration         // Остаток отсчета перед началом смены
	briefed             []Post                // Посты, подтвердившие инструктаж
	dayRemaining        time.Duration         // Остаток текущего дня
	nightElapsed        time.Duration         // Сколько длится текущая ночь
	paused              bool                  // Игровое время стоит: пауза одиночной смены или пропавший напарник
	energy              map[Post]int          // Запас энергии каждого поста
	nightsPassed        int                   // Номер текущей ночи; 1 после инструктажа, растёт после каждой сводки.
	buildings           map[int]*Building     // Постройки по индексу клетки
	barricades          map[GateID]*Barricade // Баррикады по ворота; одна баррикада на игрока
	enemies             []*Enemy              // Живые и мертвые мутанты текущей ночи
	visibility          map[Post][]uint8      // Обзор каждого поста по клеткам
	pathToCore          []float32             // Кэш поля путей к ядру; nil - пересчитать при следующем обращении
	pathToTargets       map[int][]float32     // Кэш полей путей к отдельным постройкам
	shaft               *Shaft                // Шахта лаборатории, пока стоит
	channelJammed       bool                  // Канал данных потерян: не проходят энергия, метки и просьбы
	coreJammed          bool                  // Радар ядра ослеплен ревуном рядом с ядром
	etherNoise          bool                  // В эфире вой ревуна или Фон: голос искажается, канал данных глушится
	hadRevun            bool                  // В эфире был ревун в прошлом такте; ловим момент, когда вой стих
	radioSilence        bool                  // "Тишина в эфире": канал данных выключен на ночь намеренно
	fonUntil            time.Duration         // До какого момента держится Фон после гибели последнего ревуна
	fonShield           int                   // Заряды установки лаборатории: гасят Фон сразу за ревуном
	gameTime            time.Duration         // Время, прошедшее с начала игры
	fuelStock           int                   // Количество топлива на складе
	fuelTank            map[Post]int          // Топливо в баке дизеля каждого поста, в канистрах
	queuedRadioMessages []QueuedRadioMessage  // Реплики эфира, ждущие своего времени
	stats               NightStats            // Накопительная сводка текущей ночи для отчета на рассвете
	pings               []Ping                // Метки на карте
	energyRequests      []EnergyRequest       // Запросы на получение энергии от одного поста к другому
	squarePings         []SquarePing          // Подсветки квадратов на карте
}

// NewShift занимает западный пост хостом, а в одиночной смене восточный пост ботом.
func NewShift(mode Mode) *Shift {
	shift := &Shift{
		mode:         mode,
		phase:        PhaseLobby,
		participants: map[Post]Participant{PostWest: {Callsign: CallsignFirst}},
		visibility: map[Post][]uint8{
			PostWest: make([]uint8, Cols*Rows),
			PostEast: make([]uint8, Cols*Rows),
		},
		fuelStock: FuelStock,
		stats:     newNightStats(),
	}
	if mode == ModeSolo {
		shift.participants[PostEast] = Participant{Callsign: CallsignSecond, Bot: true, Ready: true, Connected: true}
	}
	return shift
}

// Mode возвращает режим смены.
func (shift *Shift) Mode() Mode { return shift.mode }

// Phase возвращает текущий этап смены.
func (shift *Shift) Phase() Phase { return shift.phase }

// Started сообщает, что смена дошла до инструктажа или более поздней фазы.
func (shift *Shift) Started() bool {
	switch shift.phase {
	case PhaseBriefing, PhaseDay, PhaseNight, PhaseReport, PhaseEnd:
		return true
	default:
		return false
	}
}

// Participant возвращает состояние поста и признак того, что он занят.
func (shift *Shift) Participant(post Post) (Participant, bool) {
	p, ok := shift.participants[post]
	return p, ok
}

// JoinGuest занимает восточный пост со свободным позывным.
func (shift *Shift) JoinGuest() (Callsign, error) {
	if _, occupied := shift.participants[PostEast]; occupied {
		return "", ErrPostTaken
	}
	cs, ok := firstFreeCallsign(shift.participants[PostWest].Callsign)
	if !ok {
		return "", ErrPostTaken
	}
	shift.participants[PostEast] = Participant{Callsign: cs}
	return cs, nil
}

// SetConnected обновляет доступность поста для отсчёта перед стартом.
func (shift *Shift) SetConnected(post Post, connected bool) {
	if p, ok := shift.participants[post]; ok && !p.Bot {
		p.Connected = connected
		shift.participants[post] = p
		shift.reconcileLobby()
	}
}

// Leave освобождает пост при штатном уходе игрока.
func (shift *Shift) Leave(post Post) {
	if p, ok := shift.participants[post]; ok && !p.Bot {
		delete(shift.participants, post)
		shift.briefed = slices.DeleteFunc(shift.briefed, func(p Post) bool { return p == post })
		shift.reconcileLobby()
	}
}

// ReconnectExpired освобождает пост в лобби или ставит начавшуюся смену на паузу.
func (shift *Shift) ReconnectExpired(post Post) ShiftUpdate {
	if !shift.Started() {
		shift.Leave(post)
		return ShiftUpdate{LobbyChanged: true}
	}
	shift.paused = true
	return ShiftUpdate{
		SnapshotChanged: true,
		Events:          []Event{RadioEvent{From: RadioSystem, Text: "Напарник пропал из эфира"}},
	}
}

// Apply проверяет команду от человека на посту и применяет правила текущей фазы.
func (shift *Shift) Apply(from Post, cmd Command) (ShiftUpdate, error) {
	update, err := shift.handleCommand(from, cmd)
	if err != nil {
		return update, err
	}
	shift.appendRadio(&update)
	return update, nil
}

// Tick продвигает таймер текущей фазы. Переход открывает следующую фазу
// с её собственным таймером. Во время паузы игровое время стоит.
func (shift *Shift) Tick(dt time.Duration) ShiftUpdate {
	if dt <= 0 || shift.paused {
		return ShiftUpdate{}
	}
	if shift.phase == PhaseNight {
		dt = min(dt, NightSeconds*time.Second-shift.nightElapsed)
	}
	shift.gameTime += dt
	var update ShiftUpdate
	switch shift.phase {
	case PhaseStarting:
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
	case PhaseDay:
		shift.dayRemaining = max(0, shift.dayRemaining-dt)
		if shift.dayRemaining == 0 {
			update = shift.startNight(true)
		} else {
			update.SnapshotChanged = true
		}
	case PhaseNight:
		shift.nightElapsed += dt
		if shift.nightElapsed == NightSeconds*time.Second {
			update = shift.finishNight()
		} else {
			update.SnapshotChanged = true
		}
	case PhaseReport:
		update.SnapshotChanged = shift.fonUntil > shift.gameTime-dt && shift.fonUntil <= shift.gameTime
	default:
		return ShiftUpdate{}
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

// expireMapMarkers удаляет просроченные метки и запрашивает рассылку при изменении карты.
func (shift *Shift) expireMapMarkers(update *ShiftUpdate) {
	count := len(shift.pings) + len(shift.squarePings)
	shift.pings = slices.DeleteFunc(shift.pings, func(p Ping) bool { return p.Until <= shift.gameTime })
	shift.squarePings = slices.DeleteFunc(shift.squarePings, func(p SquarePing) bool { return p.Until <= shift.gameTime })
	update.SnapshotChanged = update.SnapshotChanged || count != len(shift.pings)+len(shift.squarePings)
}

// handleCommand применяет команду по типу.
func (shift *Shift) handleCommand(from Post, cmd Command) (ShiftUpdate, error) {
	if shift.phase == PhaseEnd {
		return ShiftUpdate{}, nil
	}
	p, ok := shift.participants[from]
	if p.Bot {
		return ShiftUpdate{}, nil
	}
	if !ok {
		return ShiftUpdate{}, ErrInvalidPlayer
	}
	return shift.dispatchCommand(from, p, cmd)
}

// dispatchCommand направляет команду уже проверенного участника к правилам смены.
func (shift *Shift) dispatchCommand(from Post, p Participant, cmd Command) (ShiftUpdate, error) {
	switch cmd := cmd.(type) {
	case SetCallsign:
		return shift.setCallsign(from, p, cmd.Callsign)
	case SetReady:
		return shift.setReady(from, p, cmd.Ready)
	case CompleteBriefing:
		return shift.completeBriefing(from), nil
	case StartNight:
		return shift.requestNight(from), nil
	case StartNextDay:
		return shift.startNextDay(from), nil
	case SetPaused:
		return shift.setPaused(cmd.Paused), nil
	case Build:
		return shift.placeBuilding(from, cmd.BuildingType, cmd.X, cmd.Y), nil
	case Demolish:
		return shift.demolishBuilding(from, cmd.X, cmd.Y), nil
	case RemoveBarricade:
		return shift.removeBarricade(from, cmd.Gate), nil
	case PlaceMapMarker:
		return shift.placeMapMarker(from, cmd.X, cmd.Y), nil
	case RequestSupport:
		return shift.requestSupport(from, cmd.Square), nil
	case FulfillEnergyRequest:
		return shift.fulfillEnergyRequest(from, cmd.RequestID), nil
	case PlaceBarricade, ScoutGate, RefuelDiesel, VoteOnRequest, Voice:
		return ShiftUpdate{}, ErrUnsupportedCommand
	}
	return ShiftUpdate{}, ErrUnsupportedCommand
}

// setCallsign разрешает выбрать свободный позывной до подтверждения готовности и запуска смены.
func (shift *Shift) setCallsign(from Post, p Participant, callsign Callsign) (ShiftUpdate, error) {
	if shift.Started() {
		return ShiftUpdate{}, ErrWrongPhase
	}
	if _, ok := ParseCallsign(callsign.String()); !ok {
		return ShiftUpdate{}, fmt.Errorf("%w: %q", ErrInvalidCallsign, callsign)
	}
	if p.Ready {
		return ShiftUpdate{}, ErrCallsignLocked
	}
	if shift.participants[OtherPost(from)].Callsign == callsign {
		return ShiftUpdate{}, ErrCallsignTaken
	}
	p.Callsign = callsign
	shift.participants[from] = p
	return ShiftUpdate{LobbyChanged: true}, nil
}

// setReady меняет готовность игрока и пересчитывает условия запуска смены.
func (shift *Shift) setReady(from Post, p Participant, ready bool) (ShiftUpdate, error) {
	if shift.Started() {
		return ShiftUpdate{}, ErrWrongPhase
	}
	if _, ok := shift.participants[OtherPost(from)]; ready && !ok {
		return ShiftUpdate{}, ErrPartnerMissing
	}
	p.Ready = ready
	shift.participants[from] = p
	shift.reconcileLobby()
	return ShiftUpdate{LobbyChanged: true, SnapshotChanged: shift.Started()}, nil
}

// reconcileLobby запускает отсчёт при готовности обоих постов и сбрасывает
// его, если кто-то снял готовность или потерял связь. Бот всегда готов и на связи.
func (shift *Shift) reconcileLobby() {
	if shift.Started() {
		return
	}
	west, east := shift.participants[PostWest], shift.participants[PostEast]
	if !west.Ready || !east.Ready || !west.Connected || !east.Connected {
		shift.phase = PhaseLobby
		shift.countdown = 0
		return
	}
	if shift.mode == ModeSolo {
		shift.beginBriefing()
	} else if shift.phase == PhaseLobby {
		shift.phase = PhaseStarting
		shift.countdown = lobbyCountdown
	}
}

// beginBriefing завершает отсчёт и задаёт начальную энергию постов и запас времени на первый день.
func (shift *Shift) beginBriefing() {
	shift.countdown = 0
	shift.phase = PhaseBriefing
	shift.nightsPassed = 1
	shift.dayRemaining = FirstDaySeconds * time.Second
	shift.energy = map[Post]int{PostWest: StartEnergy[PostWest], PostEast: StartEnergy[PostEast]}
	shift.initBuildings()
	shift.recomputeVision()
}

// flashReply - приватная подсказка только отправителю команды.
func flashReply(text string) ShiftUpdate {
	return ShiftUpdate{Reply: []Event{FlashEvent{Text: text}}}
}

// requireDataChannel проверяет, что канал данных доступен. Если канал
// заглушён или выключен на замеры, возвращает готовый ShiftUpdate
// с подсказкой и true; иначе false.
//
// subject - что именно не передать: метку, просьбу о помощи, энергию.
func (shift *Shift) requireDataChannel(message string) (ShiftUpdate, bool) {
	if !shift.channelJammed {
		return ShiftUpdate{}, false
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
func (shift *Shift) placeMapMarker(from Post, x, y float64) ShiftUpdate {
	if !(x >= 0 && x < Cols && y >= 0 && y < Rows) {
		return ShiftUpdate{}
	}
	if shift.phase != PhaseDay && shift.phase != PhaseNight {
		return ShiftUpdate{}
	}
	if update, down := shift.requireDataChannel("метку"); down {
		return update
	}

	shift.pings = append(shift.pings, Ping{
		X:     x,
		Y:     y,
		From:  from,
		Until: shift.gameTime + pingsLife,
	})
	shift.sayPost(from, fmt.Sprintf("Метка: %s.", SquareName(int(x), int(y))), 0, RadioOpts{})
	// shift.bot.OnPing(x, y) // TODO Будет реализовано в EFR-16
	return ShiftUpdate{SnapshotChanged: true}
}

// requestSupport подсвечивает квадрат "нужна помощь". Живёт 8 секунд,
// видна обоим, передаётся по каналу данных.
func (shift *Shift) requestSupport(from Post, square string) ShiftUpdate {
	if !IsSquareName(square) {
		return ShiftUpdate{}
	}
	if shift.phase != PhaseDay && shift.phase != PhaseNight {
		return ShiftUpdate{}
	}
	if update, down := shift.requireDataChannel("просьбу о помощи"); down {
		return update
	}

	shift.squarePings = append(shift.squarePings, SquarePing{
		Square: square,
		From:   from,
		Until:  shift.gameTime + squarePingLife,
	})
	shift.sayPost(from, fmt.Sprintf("Нужна помощь в %s!", square), 0, RadioOpts{})
	// shift.bot.OnHelp(square) // TODO Будет реализовано в EFR-16
	return ShiftUpdate{SnapshotChanged: true}
}

// fulfillEnergyRequest передаёт энергию по адресной просьбе.
// Просьба адресована конкретному посту (r.To == from), её ID пришёл от клиента.
func (shift *Shift) fulfillEnergyRequest(from Post, requestID int) ShiftUpdate {
	idx := -1
	for i, r := range shift.energyRequests {
		if r.ID == requestID && r.To == from {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ShiftUpdate{} // просьба уже исполнена или не наша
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
	// shift.bot.OnGift(req) // TODO Будет реализовано в EFR-16
	return ShiftUpdate{SnapshotChanged: true}
}
