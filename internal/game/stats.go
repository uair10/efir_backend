package game

// LostBuilding - запись о потерянной за ночь постройке.
// Используется в строке "Сломали мутанты" сводки.
type LostBuilding struct {
	Type   BuildingType
	Post   Post
	Square string
}

// DeadTurret - турель, погибшая за ночь, с числом убийств.
// Нужна только для строки "Лучшая турель": живые турели берутся из buildings.
type DeadTurret struct {
	Post   Post
	Square string
	Kills  int
}

// NightStats - статистика игру за прошедшую ночь.
type NightStats struct {
	Gates       map[GateID]int
	Kills       map[Post]int
	CoreDmg     float64
	CoreHits    map[GateID]int
	Lost        []LostBuilding // {Type, Post, Square}
	Retreated   int
	DeadTurrets []DeadTurret // {Post, Square, Kills}
	Gain        map[Post]int
	Diesel      map[Post]int
	Burned      map[Post]int
	Spilled     map[Post]int
	Bunker      []string
}

func newNightStats() NightStats {
	return NightStats{
		Gates:    map[GateID]int{},
		Kills:    map[Post]int{PostWest: 0, PostEast: 0},
		CoreHits: map[GateID]int{},
		Gain:     map[Post]int{PostWest: 0, PostEast: 0},
		Diesel:   map[Post]int{PostWest: 0, PostEast: 0},
		Burned:   map[Post]int{PostWest: 0, PostEast: 0},
		Spilled:  map[Post]int{PostWest: 0, PostEast: 0},
	}
}
