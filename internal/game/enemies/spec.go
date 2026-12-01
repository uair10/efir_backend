// Package enemies описывает типы и параметры мутантов.
package enemies

// Type - тип мутанта.
type Type string

// Типы мутантов.
const (
	Shakal Type = "shakal"
	Tusha  Type = "tusha"
	Naryv  Type = "naryv"
	Revun  Type = "revun"
)

// Spec - описание мутанта.
type Spec struct {
	Name          string
	PluralName    string // множественное число: "шакалы"
	DestroyedText string // "уничтожен" или "уничтожена"
	HP            float64
	// Speed - клеток в секунду.
	Speed float64
	// BuildingDPS - урон постройкам в секунду.
	BuildingDPS float64
	// CoreDPS - урон ядру в секунду, пока грызёт.
	CoreDPS float64
	Desc    string
}

const destroyedMasculine = "уничтожен"

// Specs - все мутанты по типу. Только для чтения.
//
//nolint:gochecknoglobals,mnd // таблица баланса с числами из эталона
var Specs = map[Type]Spec{
	Shakal: {
		Name:          "Шакал",
		PluralName:    "шакалы",
		DestroyedText: destroyedMasculine,
		HP:            24,
		Speed:         5,
		BuildingDPS:   10,
		CoreDPS:       2.5,
		Desc:          "быстрый, приходит стаями",
	},
	Tusha: {
		Name:          "Туша",
		PluralName:    "туши",
		DestroyedText: "уничтожена",
		HP:            120,
		Speed:         1.5,
		BuildingDPS:   24,
		CoreDPS:       6,
		Desc:          "медленная, держит много урона",
	},
	Naryv: {
		Name:          "Нарыв",
		PluralName:    "нарывы",
		DestroyedText: destroyedMasculine,
		HP:            44,
		Speed:         2.5,
		BuildingDPS:   0,
		CoreDPS:       0,
		Desc:          "лопается у построек: 45 урона и по 15 соседним",
	},
	Revun: {
		Name:          "Ревун",
		PluralName:    "ревуны",
		DestroyedText: destroyedMasculine,
		HP:            68,
		Speed:         1.7,
		BuildingDPS:   0,
		CoreDPS:       0,
		Desc:          "охотится на ретрансляторы, пока жив — глушит эфир, слепит радары в радиусе 4,5",
	},
}

const (
	naryvCore   = 10
	naryvBurst  = 45
	naryvSplash = 15
)

const (
	// HoverRelay - ревун встаёт на таком расстоянии от ретранслятора:
	// тот попадает в радиус глушения.
	HoverRelay = 3
	// HoverCore - ревун без ретрансляторов висит у ядра на таком расстоянии.
	HoverCore = 3.8
)
