package game

import (
	"errors"
	"fmt"

	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

var errUnknownEventValue = errors.New("unknown event value")

// RadioFrom - от кого пришла радиограмма.
type RadioFrom uint8

// Отправители радиограмм в протоколе.
const (
	invalidRadioFrom RadioFrom = iota
	RadioSystem
	RadioWest
	RadioEast
	RadioDrone
)

// MarshalText кодирует отправителя радиограммы для JSON.
func (value RadioFrom) MarshalText() ([]byte, error) {
	names := [...]string{
		RadioSystem: "sys",
		RadioWest:   "west",
		RadioEast:   "east",
		RadioDrone:  "drone",
	}
	if value == invalidRadioFrom || int(value) >= len(names) {
		return nil, fmt.Errorf("%w: %d", errUnknownEventValue, value)
	}
	return []byte(names[value]), nil
}

// SoundName - звук из набора клиента.
type SoundName uint8

// Звуки игровых событий.
const (
	invalidSound SoundName = iota
	SoundShot
	SoundShakal
	SoundTusha
	SoundBubble
	SoundBurst
	SoundHowl
	SoundCoreHit
	SoundBuild
	SoundDestroyed
	SoundSiren
	SoundDawn
	SoundDrone
	SoundData
	SoundCountFinal
)

// MarshalText кодирует имя звука для JSON.
func (value SoundName) MarshalText() ([]byte, error) {
	names := [...]string{
		SoundShot:       "shot",
		SoundShakal:     "shakal",
		SoundTusha:      "tusha",
		SoundBubble:     "bubble",
		SoundBurst:      "burst",
		SoundHowl:       "howl",
		SoundCoreHit:    "coreHit",
		SoundBuild:      "build",
		SoundDestroyed:  "destroyed",
		SoundSiren:      "siren",
		SoundDawn:       "dawn",
		SoundDrone:      "drone",
		SoundData:       "data",
		SoundCountFinal: "countFinal",
	}
	if value == invalidSound || int(value) >= len(names) {
		return nil, fmt.Errorf("%w: %d", errUnknownEventValue, value)
	}
	return []byte(names[value]), nil
}

// EffectKind - визуальный эффект на карте.
type EffectKind uint8

// Эффекты на карте.
const (
	invalidEffect EffectKind = iota
	EffectBurst
	EffectBoom
)

// MarshalText кодирует имя эффекта для JSON.
func (value EffectKind) MarshalText() ([]byte, error) {
	names := [...]string{
		EffectBurst: "burst",
		EffectBoom:  "boom",
	}
	if value == invalidEffect || int(value) >= len(names) {
		return nil, fmt.Errorf("%w: %d", errUnknownEventValue, value)
	}
	return []byte(names[value]), nil
}

// ReportRow - строка сводки.
type ReportRow struct {
	Label string
	Value string
	Bad   bool
}

// Event - событие смены. Закрытый тип-сумма.
//
//sumtype:decl
type Event interface {
	isEvent()
}

// RadioEvent - строка в рации.
type RadioEvent struct {
	From    RadioFrom
	Text    string // TODO Текста вынести в отдельный модуль
	Level   LogLevel
	Garbled bool // Событие искажено шумом в эфире
}

func (RadioEvent) isEvent() {}

// VoiceEvent - голосовое сообщение напарника.
type VoiceEvent struct {
	From    posts.Post
	Seconds int
	Garbled bool
}

func (VoiceEvent) isEvent() {}

// LogEvent - запись в журнал.
type LogEvent struct {
	Night int
	Time  string
	Text  string
	Level LogLevel
}

func (LogEvent) isEvent() {}

// SoundEvent - звук; X - клетка источника (для стерео).
type SoundEvent struct {
	Name SoundName
	X    *int
	Mine bool
}

func (SoundEvent) isEvent() {}

// ShotEvent - выстрел турели.
type ShotEvent struct {
	X1   float64
	Y1   float64
	X2   float64
	Y2   float64
	Post posts.Post
}

func (ShotEvent) isEvent() {}

// FXEvent - вспышка/взрыв.
type FXEvent struct {
	FX EffectKind
	X  float64
	Y  float64
}

func (FXEvent) isEvent() {}

// CoreHitEvent - попадание по ядру.
type CoreHitEvent struct{}

func (CoreHitEvent) isEvent() {}

// GateFlashEvent - вспышка на воротах.
type GateFlashEvent struct {
	Gate grid.GateID
}

func (GateFlashEvent) isEvent() {}

// FlashEvent - ответ только этому игроку (почему команда не прошла).
type FlashEvent struct {
	Text string
}

func (FlashEvent) isEvent() {}

// ReportEvent - сводка после ночи.
type ReportEvent struct {
	Title string
	Text  string
	Rows  []ReportRow
	Next  string
	Final bool
}

func (ReportEvent) isEvent() {}

// BuildPlacedEvent хранит состояние постройки в момент её размещения.
type BuildPlacedEvent struct {
	Building buildings.Building
}

func (BuildPlacedEvent) isEvent() {}

// BuildingLostEvent хранит состояние постройки в момент её уничтожения.
type BuildingLostEvent struct {
	Building buildings.Building
}

func (BuildingLostEvent) isEvent() {}
