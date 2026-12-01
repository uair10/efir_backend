package shift

import (
	"time"

	"github.com/uair10/efir_backend/internal/game"
)

// Barricade - временное укрепление на воротах, ставится игроком.
type Barricade struct {
	Owner game.Post     // кто поставил (один на игрока, переезжает между воротами)
	HP    float64       // текущая прочность
	MaxHP float64       // максимальная прочность
	Hit   time.Duration // таймер вспышки для клиента
}
