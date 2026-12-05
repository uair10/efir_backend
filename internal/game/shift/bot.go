package shift

import (
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// botPartner хранит пост бота для разведки. Реакции бота относятся к EFR-16.
type botPartner struct {
	post posts.Post
}

// reportOwnDrone обрабатывает успешный доклад собственного дрона бота.
func (bot *botPartner) reportOwnDrone(gate grid.GateID, description string, main bool) {}

// onScoutReport передаёт боту успешный результат вылета напарника.
func (bot *botPartner) onScoutReport(gate grid.GateID, main bool) {
}
