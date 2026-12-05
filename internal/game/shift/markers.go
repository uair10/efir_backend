package shift

import (
	"slices"
	"time"

	"github.com/uair10/efir_backend/internal/game/posts"
)

// pingsLife - сколько живет метка на карте.
const pingsLife = 6 * time.Second

// Ping - метка на карте.
type Ping struct {
	X, Y  float64
	From  posts.Post
	Until time.Duration
}

// squarePingLife - сколько живёт подсветка квадрата.
const squarePingLife = 8 * time.Second

// SquarePing - подсветка квадрата на карте.
type SquarePing struct {
	Square string
	From   posts.Post
	Until  time.Duration
}

// expireMapMarkers удаляет просроченные метки и запрашивает рассылку при изменении карты.
func (shift *Shift) expireMapMarkers(update *Update) {
	count := len(shift.pings) + len(shift.squarePings)
	shift.pings = slices.DeleteFunc(shift.pings, func(p Ping) bool { return p.Until <= shift.gameTime })
	shift.squarePings = slices.DeleteFunc(shift.squarePings, func(p SquarePing) bool { return p.Until <= shift.gameTime })
	update.SnapshotChanged = update.SnapshotChanged || count != len(shift.pings)+len(shift.squarePings)
}
