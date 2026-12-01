package shift

// Shaft - обозначение шахты, которую ставит лаборатория.
type Shaft struct {
	X, Y     int
	Breached bool
}

// isPlacedAt определяет, находится ли шахта на клетке.
func (shaft *Shaft) isPlacedAt(x, y int) bool {
	return shaft != nil && shaft.X == x && shaft.Y == y
}
