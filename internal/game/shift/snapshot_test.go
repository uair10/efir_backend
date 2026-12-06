package shift

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

func TestSnapshotEnemyVisibility(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	s.addBuilding(posts.PostWest, buildings.Radar, 8, 4)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})

	westTarget := &enemies.Enemy{ID: 1, Type: enemies.Shakal, X: 8.5, Y: 4.5, HP: 24}
	eastTarget := &enemies.Enemy{ID: 2, Type: enemies.Shakal, X: 20.5, Y: 5.5, HP: 24}
	hiddenTarget := &enemies.Enemy{ID: 3, Type: enemies.Shakal, X: 0.5, Y: 0.5, HP: 24}
	s.enemies = []*enemies.Enemy{westTarget, eastTarget, hiddenTarget}
	s.recomputeVision()

	check := func(viewer posts.Post, jammed bool, westCell, eastCell byte, wantIDs ...int) {
		t.Helper()
		view := s.Snapshot(viewer)
		assert.Equal(t, jammed, view.ChannelJammed)
		require.Len(t, view.Visibility, 600)
		assert.Regexp(t, "^[012]+$", view.Visibility)
		assert.Equal(t, westCell, view.Visibility[grid.CellIndex(8, 4)])
		assert.Equal(t, eastCell, view.Visibility[grid.CellIndex(20, 5)])
		assert.Equal(t, byte('0'), view.Visibility[grid.CellIndex(0, 0)])
		ids := make([]int, 0, len(view.Enemies))
		for _, enemy := range view.Enemies {
			ids = append(ids, enemy.ID)
		}
		assert.ElementsMatch(t, wantIDs, ids)
	}

	check(posts.PostWest, false, '1', '2', westTarget.ID, eastTarget.ID)
	check(posts.PostEast, false, '2', '1', westTarget.ID, eastTarget.ID)

	// Ревун за пределами обзора обоих постов глушит канал, но не радары.
	s.enemies = append(s.enemies, &enemies.Enemy{ID: 4, Type: enemies.Revun, X: 29.5, Y: 19.5, HP: 30})
	s.recomputeVision()

	check(posts.PostWest, true, '1', '0', westTarget.ID)
	check(posts.PostEast, true, '0', '1', eastTarget.ID)
}
