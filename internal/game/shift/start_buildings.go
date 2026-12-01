package shift

import "github.com/uair10/efir_backend/internal/game/buildings"

// EastStartBuildings - стартовые постройки Востока: у напарника с первого дня уже есть оборона.
//
//nolint:gochecknoglobals // фиксированная раскладка Восточного поста
var EastStartBuildings = []struct {
	Type buildings.Type
	X, Y int
}{
	{buildings.Radar, 20, 4},
	{buildings.Radar, 20, 15},
	{buildings.Turret, 19, 6},
	{buildings.Turret, 19, 13},
	{buildings.Turret, 23, 9},
	{buildings.Turret, 23, 11},
}
