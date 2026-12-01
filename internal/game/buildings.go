package game

import (
	"math"
	"slices"
	"time"
)

// BuildingType - тип постройки.
type BuildingType string

// IsBuildable сообщает, может ли игрок построить постройку этого типа.
func IsBuildable(t BuildingType) bool {
	return slices.Contains(Buildable, t)
}

// Типы построек.
const (
	BuildingTurret BuildingType = "turret"
	BuildingRadar  BuildingType = "radar"
	BuildingRelay  BuildingType = "relay"
	BuildingDiesel BuildingType = "diesel"
)

// BuildingTypes - все типы построек.
//
//nolint:gochecknoglobals // таблица правил смены
var BuildingTypes = []BuildingType{
	BuildingTurret, BuildingRadar, BuildingRelay, BuildingDiesel,
}

// Buildable - то, что игрок строит сам.
//
//nolint:gochecknoglobals // таблица правил смены
var Buildable = []BuildingType{BuildingTurret, BuildingRadar, BuildingRelay}

// Параметры турели и радара.
const (
	TurretRange         = 3.5
	TurretDmg           = 6
	TurretRate          = 550 * time.Millisecond
	buildingHitDuration = 150 * time.Millisecond
	// RadarVision - радиус обзора радара.
	RadarVision = 5
)

// BuildingSpec - описание постройки.
type BuildingSpec struct {
	Name  string
	Cost  int
	HP    int
	Key   string // клавиша на панели
	Desc  string
	Fixed bool // стоит с начала смены: не строится и не разбирается
}

// Buildings - все постройки по типу. Только для чтения.
//
//nolint:gochecknoglobals,mnd // таблица баланса с числами из эталона
var Buildings = map[BuildingType]BuildingSpec{
	BuildingTurret: {
		Name: "Турель",
		Cost: 20,
		HP:   40,
		Key:  "2",
		Desc: "Радиус 3,5. Стреляет только по тем, кого видит радар.",
	},
	BuildingRadar: {
		Name: "Радар",
		Cost: 15,
		HP:   25,
		Key:  "3",
		Desc: "Обзор радиусом 5. Рядом с ревуном слепнет.",
	},
	BuildingRelay: {
		Name: "Ретранслятор",
		Cost: 25,
		HP:   30,
		Key:  "5",
		Desc: "Держит рацию и канал данных, пока рядом нет ревуна. Ревуны идут прямо на него.",
	},
	BuildingDiesel: {
		Name:  "Дизель",
		Cost:  0,
		HP:    60,
		Key:   "",
		Desc:  "Стоит у ядра. Канистра (4) горит два часа ночи и даёт 20 ⚡. Работает — шумит: мутанты рядом идут на него. Сломают — топливо в баке пропадёт, утром бригада починит.",
		Fixed: true,
	},
}

// EastStartBuildings - стартовые постройки Востока: у напарника с первого дня уже есть оборона.
//
//nolint:gochecknoglobals // фиксированная раскладка из BR-9.8
var EastStartBuildings = []struct {
	Type BuildingType
	X, Y int
}{
	{BuildingRadar, 20, 4},
	{BuildingRadar, 20, 15},
	{BuildingTurret, 19, 6},
	{BuildingTurret, 19, 13},
	{BuildingTurret, 23, 9},
	{BuildingTurret, 23, 11},
}

// Building хранит состояние постройки в клетке карты.
type Building struct {
	Type       BuildingType
	X, Y       int
	Post       Post
	HP         int
	Max        int
	Cooldown   time.Duration
	Angle      float64
	Jammed     bool
	Hit        time.Duration
	Kills      int
	NightKills int
}

// NewBuilding создаёт постройку указанного типа в клетке поста.
func NewBuilding(buildingType BuildingType, posX, posY int, post Post) *Building {
	hp := Buildings[buildingType].HP
	return &Building{
		Type: buildingType,
		X:    posX,
		Y:    posY,
		Post: post,
		HP:   hp,
		Max:  hp,
	}
}

// Damage наносит урон и возвращает true, если постройка разрушена.
func (b *Building) Damage(dmg int) bool {
	if dmg <= 0 {
		return false
	}
	b.HP -= dmg
	b.Hit = buildingHitDuration
	return b.HP <= 0
}

// TickCooldown уменьшает оставшееся время перезарядки турели.
func (b *Building) TickCooldown(dt time.Duration) {
	if dt > 0 {
		b.Cooldown = max(0, b.Cooldown-dt)
	}
}

// CanFire сообщает, готова ли турель к выстрелу.
func (b *Building) CanFire() bool {
	return b.Type == BuildingTurret && b.IsAlive() && b.Cooldown == 0
}

// Fire наводится на цель и возвращает урон, который надо применить.
func (b *Building) Fire(targetX, targetY float64) int {
	b.Cooldown = TurretRate
	center := b.Center()
	b.Angle = math.Atan2(targetY-center.Y, targetX-center.X)
	return TurretDmg
}

// IsAlive - постройка ещё стоит.
func (b *Building) IsAlive() bool { return b.HP > 0 }

// Cell - индекс клетки, на которой стоит постройка.
func (b *Building) Cell() int { return CellIndex(b.X, b.Y) }

// Center возвращает точку, от которой считаются обзор, глушение и направление выстрела.
func (b *Building) Center() Vec2 {
	return Cell{X: b.X, Y: b.Y}.center()
}
