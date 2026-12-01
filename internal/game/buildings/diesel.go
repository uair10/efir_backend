package buildings

import (
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// DieselPos - дизели стоят у ядра с начала смены, по одному на пост.
//
//nolint:gochecknoglobals,mnd // таблица правил смены
var DieselPos = map[posts.ID]grid.Cell{
	posts.West: {X: 12, Y: 9},
	posts.East: {X: 17, Y: 10},
}

// IsDieselCell проверяет, отведена ли клетка под дизель.
func IsDieselCell(x, y int) bool {
	cell := grid.Cell{X: x, Y: y}
	return cell == DieselPos[posts.West] || cell == DieselPos[posts.East]
}
