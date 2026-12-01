package game

import (
	"math"
	"slices"
	"strings"
)

// Snapshot - состояние смены глазами одного игрока.
// Содержит данные, доступные этому посту.
type Snapshot struct {
	Phase               Phase      // Текущий этап смены.
	Night               int        // Номер текущей ночи, начиная с 1.
	Paused              bool       // Приостановлена ли смена.
	CanPause            bool       // Можно ли ставить паузу (только solo).
	DaySecondsRemaining float64    // Секунд до ночи.
	EarlyBonus          int        // ⚡ за ранний старт прямо сейчас.
	NightSecondsElapsed float64    // Секунд ночи прошло, 0..NightSeconds.
	NightAccelerated    bool       // Время ночи сейчас ускорено.
	Energy              int        // Энергия получателя.
	MateEnergy          int        // Энергия напарника.
	FuelStock           int        // Канистры на складе бункера (общий запас).
	FuelTank            float64    // Канистры в баке своего дизеля (дробно).
	MateFuelTank        float64    // Канистры в баке дизеля напарника.
	CoreHP              float64    // Прочность ядра.
	Card                *CardView  // Просьба бункера (день); nil - нет.
	Shaft               *ShaftView // Шахта лаборатории; nil - нет.
	OpenGate            *GateID    // Ворота для беженцев до утра; nil - нет.
	EtherNoise          bool       // Помехи Фона в рации.
	ChannelJammed       bool       // Канал данных заглушён.
	CoreJammed          bool       // Радар ядра ослеплён ревуном.
	Briefed             []Post     // Посты, подтвердившие инструктаж.
	Visibility          string     // Cols*Rows клеток по строкам: 0 — скрыта, 1 — свой радар, 2 — радар напарника.
	Buildings           []BuildingView
	Enemies             []EnemyView // Только видимые этому игроку.
	Barricades          []BarricadeView
	GateIntel           map[GateID]GateIntel // Только разведанные ворота.
	Drones              []DroneView
	Pings               []PingView
	SquarePings         []SquarePingView
	EnergyRequests      []EnergyRequest // Запросы бота этому игроку.
	ScoutedToday        bool
}

// BuildingView - постройка на карте, как её видит игрок.
type BuildingView struct {
	Type   BuildingType
	X      int
	Y      int
	Post   Post
	HP     float64
	MaxHP  float64
	Angle  float64 // Куда смотрит ствол турели, радианы.
	Jammed bool    // Ретранслятор/радар заглушён ревуном.
	Hit    bool    // По постройке только что попали - мигает.
	Kills  int     // Сколько убила турель.
}

// EnemyView - мутант в обзоре игрока.
type EnemyView struct {
	ID    int
	Type  EnemyType
	X     float64
	Y     float64
	HP    float64
	MaxHP float64
	Dir   float64 // Направление движения, радианы.
	Hit   bool    // Только что попали - мигает.
	Gate  GateID  // Из каких ворот пришёл.
}

// BarricadeView - баррикада у ворот.
type BarricadeView struct {
	Gate  GateID
	Owner Post // Кто поставил; ворота могут быть на чужой стороне.
	HP    float64
	MaxHP float64
	Hit   bool
}

// GateIntel - что известно о воротах после разведки.
// При потере дрона оценка и направление удара неизвестны.
type GateIntel struct {
	Lost     bool
	Estimate int  // Оценка числа отметок с погрешностью дрона.
	Main     bool // Основной удар идёт через эти ворота.
}

// DroneView - разведывательный дрон на карте.
type DroneView struct {
	Gate     GateID
	By       Post
	Progress float64 // 0..1: достигает ворот на 0.5, возвращается на 1.
}

// PingView - метка на клетке карты.
type PingView struct {
	X    float64
	Y    float64
	From Post
	Left float64 // 0..1: сколько осталось жить метке.
}

// SquarePingView - метка на квадрате карты.
type SquarePingView struct {
	Square string
	From   Post
}

// ShaftView - шахта лаборатории: клетка, которую просят прикрыть.
type ShaftView struct {
	X        int
	Y        int
	Pending  bool // Ещё голосуют.
	Breached bool // Пробита.
}

// CardView - просьба бункера на сегодня.
type CardView struct {
	From     string // «Лаборатория», «Совет бункера»…
	Title    string
	Text     string  // Лор и намёк на последствия.
	Price    *string // Цена словами; nil - платить нечем, но последствия есть.
	Vote     *bool   // Свой голос; nil - не голосовал.
	MateVote *bool   // Голос напарника; nil - не голосовал.
	Result   *string // "yes"/"no"/nil - ещё голосуют.
	Note     *string // Почему не принято, хотя оба «за».
}

// EnergyRequest - просьба бота-напарника подкинуть энергии.
type EnergyRequest struct {
	ID   int
	From Post         // кто просит (адресат запроса)
	To   Post         // кому адресовано: этот пост должен оплатить
	Type BuildingType // что хотят построить (для UI)
	Cost int
}

// BriefingSnapshot возвращает снапшот игры на этапе брифинга.
func BriefingSnapshot(viewer Post, mode Mode, paused bool) Snapshot {
	return Snapshot{
		Phase:               PhaseBriefing,
		Night:               1,
		Paused:              paused,
		CanPause:            mode == ModeSolo,
		DaySecondsRemaining: FirstDaySeconds,
		Energy:              StartEnergy[viewer],
		MateEnergy:          StartEnergy[OtherPost(viewer)],
		FuelStock:           FuelStock,
		CoreHP:              InitialCoreHP,
		Visibility:          strings.Repeat("0", Cols*Rows),
	}
}

// Snapshot возвращает снимок начавшейся смены для данного поста.
func (shift *Shift) Snapshot(viewer Post) Snapshot {
	if !shift.Started() {
		view := BriefingSnapshot(viewer, shift.mode, shift.paused)
		view.Phase = shift.phase
		return view
	}
	mate := OtherPost(viewer)
	view := Snapshot{
		Phase:               shift.phase,
		Night:               shift.nightsPassed,
		Paused:              shift.paused,
		CanPause:            shift.mode == ModeSolo,
		DaySecondsRemaining: shift.dayRemaining.Seconds(),
		NightSecondsElapsed: shift.nightElapsed.Seconds(),
		Energy:              shift.energy[viewer],
		MateEnergy:          shift.energy[mate],
		FuelStock:           shift.fuelStock,
		FuelTank:            float64(shift.fuelTank[viewer]),
		MateFuelTank:        float64(shift.fuelTank[mate]),
		CoreHP:              InitialCoreHP,
		EtherNoise:          shift.etherNoise,
		ChannelJammed:       shift.channelJammed,
		CoreJammed:          shift.coreJammed,
		Briefed:             slices.Clone(shift.briefed),
		Visibility:          shift.snapshotVisibility(viewer),
		Buildings:           shift.snapshotBuildings(),
		Enemies:             shift.snapshotEnemies(viewer),
	}
	if shift.phase == PhaseDay {
		view.EarlyBonus = shift.earlyBonus()
	}
	shift.addSupportViews(viewer, &view)
	return view
}

// snapshotVisibility кодирует обзор поста по строкам и скрывает клетки за заглушённым каналом.
func (shift *Shift) snapshotVisibility(viewer Post) string {
	var vision strings.Builder
	vision.Grow(Cols * Rows)
	for index := range Cols * Rows {
		cell := shift.visionAt(viewer, index)
		if cell == jammedMateCell {
			cell = hiddenCell
		}
		vision.WriteByte(cell)
	}
	return vision.String()
}

// snapshotBuildings копирует постройки обоих постов в порядке клеток карты.
func (shift *Shift) snapshotBuildings() []BuildingView {
	views := make([]BuildingView, 0, len(shift.buildings))
	for index := range Cols * Rows {
		if b := shift.buildings[index]; b != nil {
			views = append(views, BuildingView{
				Type: b.Type, X: b.X, Y: b.Y, Post: b.Post,
				HP: float64(b.HP), MaxHP: float64(b.Max), Angle: b.Angle,
				Jammed: b.Jammed, Hit: b.Hit > 0, Kills: b.Kills,
			})
		}
	}
	return views
}

// snapshotEnemies включает только живых мутантов в обзоре получателя.
func (shift *Shift) snapshotEnemies(viewer Post) []EnemyView {
	var views []EnemyView
	for _, enemy := range shift.enemies {
		x, y := int(math.Floor(enemy.X)), int(math.Floor(enemy.Y))
		if enemy.Dead || !InBounds(x, y) {
			continue
		}
		cell := shift.visionAt(viewer, CellIndex(x, y))
		if cell == ownCell || cell == mateCell {
			views = append(views, EnemyView{
				ID: enemy.ID, Type: enemy.Type, X: enemy.X, Y: enemy.Y,
				HP: enemy.HP, MaxHP: enemy.Max, Dir: enemy.Dir, Hit: enemy.Hit > 0, Gate: enemy.Gate,
			})
		}
	}
	return views
}

// addSupportViews дополняет снимок укреплениями, активными метками и адресными запросами.
func (shift *Shift) addSupportViews(viewer Post, view *Snapshot) {
	for _, gate := range GateIDs {
		if b := shift.barricades[gate]; b != nil {
			view.Barricades = append(view.Barricades, BarricadeView{Gate: gate, Owner: b.Owner, HP: b.HP, MaxHP: b.Max, Hit: b.Hit > 0})
		}
	}
	for _, ping := range shift.pings {
		if left := ping.Until - shift.gameTime; left > 0 {
			view.Pings = append(view.Pings, PingView{X: ping.X, Y: ping.Y, From: ping.From, Left: float64(left) / float64(pingsLife)})
		}
	}
	for _, ping := range shift.squarePings {
		if ping.Until > shift.gameTime {
			view.SquarePings = append(view.SquarePings, SquarePingView{Square: ping.Square, From: ping.From})
		}
	}
	for _, request := range shift.energyRequests {
		if request.To == viewer {
			view.EnergyRequests = append(view.EnergyRequests, request)
		}
	}
}
