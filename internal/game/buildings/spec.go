// Package buildings описывает типы и параметры построек.
package buildings

import (
	"slices"
	"time"
)

// Type - тип постройки.
type Type string

// IsBuildable сообщает, может ли игрок построить постройку этого типа.
func IsBuildable(t Type) bool {
	return slices.Contains(Buildable, t)
}

// Типы построек.
const (
	Turret Type = "turret"
	Radar  Type = "radar"
	Relay  Type = "relay"
	Diesel Type = "diesel"
)

// Types - все типы построек.
//
//nolint:gochecknoglobals // таблица правил смены
var Types = []Type{
	Turret, Radar, Relay, Diesel,
}

// Buildable - то, что игрок строит сам.
//
//nolint:gochecknoglobals // таблица правил смены
var Buildable = []Type{Turret, Radar, Relay}

// Параметры турели и радара.
const (
	TurretRange = 3.5
	TurretDmg   = 6
	TurretRate  = 550 * time.Millisecond
	// RadarVision - радиус обзора радара.
	RadarVision = 5
)

// Spec - описание постройки.
type Spec struct {
	Name  string
	Cost  int
	HP    int
	Key   string // клавиша на панели
	Desc  string
	Fixed bool // стоит с начала смены: не строится и не разбирается
}

// Specs - все постройки по типу. Только для чтения.
//
//nolint:gochecknoglobals,mnd // таблица баланса с числами из эталона
var Specs = map[Type]Spec{
	Turret: {
		Name: "Турель",
		Cost: 20,
		HP:   40,
		Key:  "2",
		Desc: "Радиус 3,5. Стреляет только по тем, кого видит радар.",
	},
	Radar: {
		Name: "Радар",
		Cost: 15,
		HP:   25,
		Key:  "3",
		Desc: "Обзор радиусом 5. Рядом с ревуном слепнет.",
	},
	Relay: {
		Name: "Ретранслятор",
		Cost: 25,
		HP:   30,
		Key:  "5",
		Desc: "Держит рацию и канал данных, пока рядом нет ревуна. Ревуны идут прямо на него.",
	},
	Diesel: {
		Name:  "Дизель",
		Cost:  0,
		HP:    60,
		Key:   "",
		Desc:  "Стоит у ядра. Канистра (4) горит два часа ночи и даёт 20 ⚡. Работает — шумит: мутанты рядом идут на него. Сломают — топливо в баке пропадёт, утром бригада починит.",
		Fixed: true,
	},
}
