package enemies

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uair10/efir_backend/internal/game/grid"
)

func TestMoveConsumesOnlyTimeToCellCenter(t *testing.T) {
	t.Parallel()
	from := grid.Cell{X: 3, Y: 4}.Center()
	next := grid.Cell{X: 4, Y: 4}

	partial := Move(from, next, 2, 0.25)
	assert.False(t, partial.Arrived)
	assert.Equal(t, grid.Vec2{X: 4, Y: 4.5}, partial.Position)
	assert.Zero(t, partial.Remaining)

	arrived := Move(from, next, 2, 0.75)
	assert.True(t, arrived.Arrived)
	assert.Equal(t, next.Center(), arrived.Position)
	assert.InDelta(t, 0.25, arrived.Remaining, 0)
}
