package enemies

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

const (
	mainGateShare    = 0.55
	waveStart        = 6 * time.Second
	waveQuietAtDawn  = 40 * time.Second
	waveSpawnWindow  = 10 * time.Second
	revunSpawnWindow = 3 * time.Second
)

// Spawn задаёт запланированный выход мутанта. Время отсчитывается с начала ночи.
type Spawn struct {
	At   time.Duration
	Wave int
	Type Type
	Gate grid.GateID
}

// Plan хранит направление основного удара и расписание ночи.
type Plan struct {
	MainGate grid.GateID
	Waves    int
	Spawns   []Spawn
}

type nightPlanner struct {
	Plan

	random func() float64
	spread time.Duration
}

// PlanNight распределяет мутантов по волнам и воротам до начала ночи.
//
//nolint:mnd // формулы количества волн и мутантов
func PlanNight(night int, duration time.Duration, previous grid.GateID, random func() float64) Plan {
	otherGates := gatesExcept(previous)
	plan := nightPlanner{random: random, spread: duration - waveQuietAtDawn}
	plan.MainGate = otherGates[plan.randomIndex(len(otherGates))]
	plan.Waves = 2 + night/2
	otherGates = gatesExcept(plan.MainGate)
	plan.addEnemies(Shakal, 4+3*night, otherGates)
	if night >= 2 {
		plan.addEnemies(Tusha, 2*(night-1), otherGates)
	}
	if night >= 3 {
		plan.addEnemies(Naryv, night-1, otherGates)
	}
	for _, post := range revunSpawnPosts(night, grid.Gates[plan.MainGate].Post, plan.randomIndex) {
		plan.addRevun(post)
	}
	slices.SortStableFunc(plan.Spawns, func(a, b Spawn) int { return cmp.Compare(a.At, b.At) })
	return plan.Plan
}

// gatesExcept перечисляет ворота, доступные для выбора основного или бокового удара.
func gatesExcept(excluded grid.GateID) []grid.GateID {
	gates := make([]grid.GateID, 0, len(grid.GateIDs))
	for _, gate := range grid.GateIDs {
		if gate != excluded {
			gates = append(gates, gate)
		}
	}
	return gates
}

// addEnemies распределяет мутантов по волнам и резервирует нужную долю для основных ворот.
func (plan *nightPlanner) addEnemies(kind Type, count int, otherGates []grid.GateID) {
	mainCount := int(math.Round(mainGateShare * float64(count)))
	for i := range count {
		gate := plan.MainGate
		if i >= mainCount {
			gate = otherGates[plan.randomIndex(len(otherGates))]
		}
		wave := plan.randomIndex(plan.Waves)
		if kind == Shakal && i < plan.Waves {
			wave = i // Каждая волна получает хотя бы одного мутанта.
		}
		plan.schedule(kind, gate, wave, waveSpawnWindow)
	}
}

// revunSpawnPosts задаёт расписание сторон выхода по ночам.
//
//nolint:mnd // выходы ревунов привязаны к номерам ночей
func revunSpawnPosts(night int, mainPost posts.ID, randomIndex func(int) int) []posts.ID {
	switch night {
	case 3:
		return []posts.ID{posts.East}
	case 4:
		return []posts.ID{posts.West}
	case 5:
		return []posts.ID{[2]posts.ID{posts.West, posts.East}[randomIndex(2)]}
	case 6:
		return []posts.ID{posts.West, posts.East}
	case 7:
		return []posts.ID{posts.West, posts.East, mainPost}
	default:
		return nil
	}
}

// addRevun ставит ревуна во вторую волну со стороны указанного поста.
func (plan *nightPlanner) addRevun(post posts.ID) {
	gate := plan.MainGate
	if grid.Gates[gate].Post != post {
		gates := make([]grid.GateID, 0, len(grid.GateIDs))
		for _, candidate := range grid.GateIDs {
			if grid.Gates[candidate].Post == post {
				gates = append(gates, candidate)
			}
		}
		gate = gates[plan.randomIndex(len(gates))]
	}
	plan.schedule(Revun, gate, 1, revunSpawnWindow)
}

// schedule назначает выход в пределах заданного окна после начала волны.
func (plan *nightPlanner) schedule(kind Type, gate grid.GateID, wave int, window time.Duration) {
	at := waveStart + time.Duration(wave)*plan.spread/time.Duration(plan.Waves-1)
	at += time.Duration(plan.random() * float64(window))
	plan.Spawns = append(plan.Spawns, Spawn{At: at, Wave: wave, Type: kind, Gate: gate})
}

func (plan *nightPlanner) randomIndex(length int) int {
	return int(plan.random() * float64(length))
}
