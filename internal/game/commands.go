package game

import (
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// Command - команда игрока на любом этапе смены.
// Закрытый тип-сумма: каждая реализация - конкретная команда.
//
//sumtype:decl
type Command interface {
	isCommand()
}

// SetCallsign меняет позывной игрока до старта.
type SetCallsign struct {
	Callsign Callsign
}

// isCommand включает смену позывного в закрытый набор команд игры.
func (SetCallsign) isCommand() {}

// SetReady меняет готовность игрока в лобби.
type SetReady struct {
	Ready bool
}

// isCommand включает изменение готовности в закрытый набор команд игры.
func (SetReady) isCommand() {}

// CompleteBriefing - игрок подтвердил инструктаж.
type CompleteBriefing struct{}

func (CompleteBriefing) isCommand() {}

// Build - построить здание.
type Build struct {
	BuildingType buildings.Type
	X            int
	Y            int
}

func (Build) isCommand() {}

// Demolish - снести постройку.
type Demolish struct {
	X int
	Y int
}

func (Demolish) isCommand() {}

// PlaceBarricade - поставить баррикаду на воротах.
type PlaceBarricade struct {
	Gate grid.GateID
}

func (PlaceBarricade) isCommand() {}

// RemoveBarricade - снять баррикаду.
type RemoveBarricade struct {
	Gate grid.GateID
}

func (RemoveBarricade) isCommand() {}

// ScoutGate - запустить дрон к воротам.
type ScoutGate struct {
	Gate grid.GateID
}

func (ScoutGate) isCommand() {}

// PlaceMapMarker - метка на клетке.
type PlaceMapMarker struct {
	X float64
	Y float64
}

func (PlaceMapMarker) isCommand() {}

// RequestSupport - просьба о помощи по квадрату.
type RequestSupport struct {
	Square string
}

func (RequestSupport) isCommand() {}

// FulfillEnergyRequest - ответ на просьбу бота по идентификатору запроса.
type FulfillEnergyRequest struct {
	RequestID int
}

func (FulfillEnergyRequest) isCommand() {}

// RefuelDiesel - залить канистру со склада в свой дизель (день).
type RefuelDiesel struct{}

func (RefuelDiesel) isCommand() {}

// VoteOnRequest - голос по просьбе бункера (день); переголосовать нельзя.
type VoteOnRequest struct {
	Yes bool
}

func (VoteOnRequest) isCommand() {}

// StartNight - хозяин досрочно начинает ночь.
type StartNight struct{}

func (StartNight) isCommand() {}

// SetPaused - пауза (только solo).
type SetPaused struct {
	Paused bool
}

func (SetPaused) isCommand() {}

// StartNextDay - хозяин начинает следующий день после сводки.
type StartNextDay struct{}

func (StartNextDay) isCommand() {}

// Voice - голосовое сообщение ушло в эфир (секунды).
type Voice struct {
	Seconds float64
	From    posts.Post
	Garbled bool
}

func (Voice) isCommand() {}
