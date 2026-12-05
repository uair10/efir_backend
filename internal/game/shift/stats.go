package shift

import (
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// LostBuilding - запись о потерянной за ночь постройке.
// Используется в строке "Сломали мутанты" сводки.
type LostBuilding struct {
	Type   buildings.Type
	Post   posts.Post
	Square string
}

// DeadTurret - турель, погибшая за ночь, с числом убийств.
// Нужна только для строки "Лучшая турель": живые турели берутся из buildings.
type DeadTurret struct {
	Post   posts.Post
	Square string
	Kills  int
}

// NightStats - статистика игру за прошедшую ночь.
type NightStats struct {
	Gates       map[grid.GateID]int
	Kills       map[posts.Post]int
	CoreDamage  float64
	CoreHits    map[grid.GateID]int
	Lost        []LostBuilding // {Type, Post, Square}
	Retreated   int
	DeadTurrets []DeadTurret // {Post, Square, Kills}
	Gain        map[posts.Post]int
	Diesel      map[posts.Post]int
	Burned      map[posts.Post]int
	Spilled     map[posts.Post]int
	Bunker      []string
}

func newNightStats() NightStats {
	return NightStats{
		Gates:    map[grid.GateID]int{},
		Kills:    map[posts.Post]int{posts.PostWest: 0, posts.PostEast: 0},
		CoreHits: map[grid.GateID]int{},
		Gain:     map[posts.Post]int{posts.PostWest: 0, posts.PostEast: 0},
		Diesel:   map[posts.Post]int{posts.PostWest: 0, posts.PostEast: 0},
		Burned:   map[posts.Post]int{posts.PostWest: 0, posts.PostEast: 0},
		Spilled:  map[posts.Post]int{posts.PostWest: 0, posts.PostEast: 0},
	}
}
