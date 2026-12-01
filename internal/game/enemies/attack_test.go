package enemies

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uair10/efir_backend/internal/game/grid"
)

func TestAttackBuildingNaryv(t *testing.T) {
	t.Parallel()
	center := AttackBuilding(Naryv, grid.Cell{X: 4, Y: 4}, 0.05)
	assert.True(t, center.Burst)
	assert.InDelta(t, 45, center.Direct, 0)
	assert.Len(t, center.Splash, 8)
	assert.Contains(t, center.Splash, CellDamage{Cell: grid.Cell{X: 3, Y: 3}, Damage: 15})

	corner := AttackBuilding(Naryv, grid.Cell{}, 0.05)
	assert.Equal(t, []CellDamage{
		{Cell: grid.Cell{X: 1}, Damage: 15},
		{Cell: grid.Cell{Y: 1}, Damage: 15},
		{Cell: grid.Cell{X: 1, Y: 1}, Damage: 15},
	}, corner.Splash)
}
