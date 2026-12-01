package enemies

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

func TestNightPlan(t *testing.T) {
	t.Parallel()
	random := func() float64 { return 0.5 }
	const duration = 140 * time.Second
	var previous grid.GateID
	for night, expected := range []struct {
		waves, shakal, tusha, naryv, westRevun, eastRevun int
	}{
		{2, 7, 0, 0, 0, 0},
		{3, 10, 2, 0, 0, 0},
		{3, 13, 4, 2, 0, 1},
		{4, 16, 6, 3, 1, 0},
		{4, 19, 8, 4, 0, 1},
		{5, 22, 10, 5, 1, 1},
		{5, 25, 12, 6, 1, 1},
	} {
		plan := PlanNight(night+1, duration, previous, random)
		require.NotEqual(t, previous, plan.MainGate)
		previous = plan.MainGate
		assert.Equal(t, expected.waves, plan.Waves)
		counts := make(map[Type]int)
		main := make(map[Type]int)
		revuns := make(map[posts.ID]int)
		waves := make(map[int]bool)
		var lastTime time.Duration
		for _, spawn := range plan.Spawns {
			assert.GreaterOrEqual(t, spawn.At, lastTime)
			assert.Less(t, spawn.At, duration)
			lastTime = spawn.At
			waves[spawn.Wave] = true
			counts[spawn.Type]++
			if spawn.Gate == plan.MainGate {
				main[spawn.Type]++
			}
			if spawn.Type == Revun {
				revuns[grid.Gates[spawn.Gate].Post]++
			}
		}
		assert.Len(t, waves, expected.waves)
		for kind, count := range map[Type]int{Shakal: expected.shakal, Tusha: expected.tusha, Naryv: expected.naryv} {
			assert.Equal(t, count, counts[kind], kind)
			assert.Equal(t, int(math.Round(0.55*float64(count))), main[kind], kind)
		}
		if night+1 == 7 {
			revuns[grid.Gates[plan.MainGate].Post]--
			assert.GreaterOrEqual(t, main[Revun], 1)
		}
		assert.Equal(t, expected.westRevun, revuns[posts.West])
		assert.Equal(t, expected.eastRevun, revuns[posts.East])
	}
}
