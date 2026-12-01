package grid

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uair10/efir_backend/internal/game/posts"
)

func TestSquareHelpers(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		cell   Cell
		name   string
		origin Cell
	}{
		{Cell{X: 0, Y: 0}, "А1", Cell{X: 0, Y: 0}},
		{Cell{X: 5, Y: 7}, "Б2", Cell{X: 5, Y: 5}},
		{Cell{X: 29, Y: 19}, "Е4", Cell{X: 25, Y: 15}},
	} {
		assert.Equal(t, tc.name, SquareName(tc.cell.X, tc.cell.Y))
		assert.Equal(t, tc.origin, SquareOrigin(tc.name))
		assert.True(t, IsSquareName(tc.name))
	}
	assert.False(t, IsSquareName("A1"), "латинская A не входит в сетку")
	assert.Equal(t, Cell{X: 0, Y: 5}, SquareOrigin("A2"))
}

func TestMapHelpers(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		x, y           int
		inBounds, core bool
	}{{-1, 0, false, false}, {29, 19, true, false}, {30, 20, false, false}, {14, 9, true, true}, {15, 10, true, true}, {16, 10, true, false}} {
		assert.Equal(t, tc.inBounds, InBounds(tc.x, tc.y))
		assert.Equal(t, tc.core, IsCore(tc.x, tc.y))
	}
	east := posts.East
	for _, tc := range []struct {
		x, y float64
		post *posts.ID
		want GateID
	}{{3, 10, nil, GateW}, {26, 10, nil, GateE}, {3, 10, &east, GateSE}} {
		assert.Equal(t, tc.want, NearestGate(tc.x, tc.y, tc.post))
	}
	for _, tc := range []struct {
		gate GateID
		want Vec2
	}{{GateW, Vec2{X: 10, Y: 10}}, {GateE, Vec2{X: 20, Y: 10}}} {
		assert.Equal(t, tc.want, GateApproach(tc.gate, 5))
	}
}
