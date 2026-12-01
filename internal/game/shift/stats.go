package shift

import (
	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/grid"
)

// LostBuilding - запись о потерянной за ночь постройке.
// Используется в строке "Сломали мутанты" сводки.
type LostBuilding struct {
	Type   buildings.Type
	Post   game.Post
	Square string
}

// DeadTurret - турель, погибшая за ночь, с числом убийств.
// Нужна только для строки "Лучшая турель": живые турели берутся из buildings.
type DeadTurret struct {
	Post   game.Post
	Square string
	Kills  int
}

// NightStats - статистика игру за прошедшую ночь.
type NightStats struct {
	Gates       map[grid.GateID]int
	Kills       map[game.Post]int
	CoreDamage  float64
	CoreHits    map[grid.GateID]int
	Lost        []LostBuilding // {Type, Post, Square}
	Retreated   int
	DeadTurrets []DeadTurret // {Post, Square, Kills}
	Gain        map[game.Post]int
	Diesel      map[game.Post]int
	Burned      map[game.Post]int
	Spilled     map[game.Post]int
	Bunker      []string
}

func newNightStats() NightStats {
	return NightStats{
		Gates:    map[grid.GateID]int{},
		Kills:    map[game.Post]int{game.PostWest: 0, game.PostEast: 0},
		CoreHits: map[grid.GateID]int{},
		Gain:     map[game.Post]int{game.PostWest: 0, game.PostEast: 0},
		Diesel:   map[game.Post]int{game.PostWest: 0, game.PostEast: 0},
		Burned:   map[game.Post]int{game.PostWest: 0, game.PostEast: 0},
		Spilled:  map[game.Post]int{game.PostWest: 0, game.PostEast: 0},
	}
}
