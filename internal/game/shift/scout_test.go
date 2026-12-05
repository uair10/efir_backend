package shift

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

func TestScoutFlightAndDailyLimit(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	s.nightPlan = enemies.Plan{MainGate: grid.GateW, Spawns: []enemies.Spawn{
		{Gate: grid.GateW, Type: enemies.Shakal},
	}}
	s.random = func() float64 { return 0.5 }
	west, east := posts.PostWest, posts.PostEast
	cmd := game.ScoutGate{Gate: grid.GateW}
	s.energy[west] = 9
	assert.Equal(t, []game.Event{game.FlashEvent{Text: "Не хватает энергии на вылет: нужно 10 ⚡."}},
		applyShiftCommand(t, s, west, cmd).Reply)
	assert.False(t, s.Snapshot(west).ScoutedToday)

	s.energy[west] = 10
	require.True(t, applyShiftCommand(t, s, west, cmd).SnapshotChanged)
	view := s.Snapshot(west)
	assert.Zero(t, view.Energy)
	assert.True(t, view.ScoutedToday)
	assert.False(t, s.Snapshot(east).ScoutedToday)
	assert.Equal(t, []game.DroneView{{Gate: grid.GateW, By: west}}, view.Drones)

	s.Tick(1600 * time.Millisecond)
	assert.Equal(t, []game.DroneView{{Gate: grid.GateW, By: west, Progress: 0.5}}, s.Snapshot(west).Drones)
	s.Tick(1599 * time.Millisecond)
	assert.Empty(t, s.Snapshot(west).GateIntel)
	require.Len(t, s.Snapshot(west).Drones, 1)

	update := s.Tick(time.Millisecond)
	assertScoutReport(t, update, west)
	view = s.Snapshot(west)
	assert.Empty(t, view.Drones)
	assert.Equal(t, map[grid.GateID]game.GateIntel{
		grid.GateW: {EstimateEnemies: 1, MainAttack: true},
	}, view.GateIntel)
	assert.Equal(t, view.GateIntel, s.Snapshot(east).GateIntel)
	assert.Empty(t, s.Tick(time.Millisecond).PostEvents)
	assert.Equal(t, []game.Event{game.FlashEvent{Text: "Дрон уже летал сегодня. Следующий вылет завтра."}},
		applyShiftCommand(t, s, west, cmd).Reply)

	applyShiftCommand(t, s, west, game.StartNight{})
	assert.Equal(t, []game.Event{game.FlashEvent{Text: "Дрон летает только днём: ночью его собьёт Фон."}},
		applyShiftCommand(t, s, west, cmd).Reply)
	s.pendingSpawns = nil
	s.Tick(time.Minute)
	require.Equal(t, game.PhaseReport, s.Phase())
	require.True(t, applyShiftCommand(t, s, west, game.StartNextDay{}).SnapshotChanged)
	view = s.Snapshot(west)
	assert.False(t, view.ScoutedToday)
	assert.Empty(t, view.GateIntel)
	require.True(t, applyShiftCommand(t, s, west, cmd).SnapshotChanged)
}

func TestScoutFinishesAtNightfallAndHidesForeignIntelDuringJam(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	s.nightPlan = enemies.Plan{MainGate: grid.GateW}
	s.random = func() float64 { return 0.5 }
	west, east := posts.PostWest, posts.PostEast
	require.True(t, applyShiftCommand(t, s, west, game.ScoutGate{Gate: grid.GateW}).SnapshotChanged)
	require.True(t, applyShiftCommand(t, s, east, game.ScoutGate{Gate: grid.GateE}).SnapshotChanged)

	update := applyShiftCommand(t, s, west, game.StartNight{})
	require.Equal(t, game.PhaseNight, s.Phase())
	for _, post := range []posts.Post{west, east} {
		assert.Contains(t, update.PostEvents[post], game.SoundEvent{Name: game.SoundData, Mine: true})
		view := s.Snapshot(post)
		assert.Empty(t, view.Drones)
		assert.Len(t, view.GateIntel, 2)
	}
	s.enemies = []*enemies.Enemy{{Type: enemies.Revun, X: 20.5, Y: 4.5}}
	s.Tick(time.Millisecond)
	for post, ownGate := range map[posts.Post]grid.GateID{west: grid.GateW, east: grid.GateE} {
		view := s.Snapshot(post)
		require.True(t, view.ChannelJammed)
		assert.Len(t, view.GateIntel, 1)
		assert.Contains(t, view.GateIntel, ownGate)
	}
}

func TestScoutEstimateUpdatesWhenBarricadeMoves(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	s.nightPlan = enemies.Plan{MainGate: grid.GateW, Spawns: []enemies.Spawn{
		{Gate: grid.GateW, Type: enemies.Tusha},
		{Gate: grid.GateW, Type: enemies.Shakal},
		{Gate: grid.GateW, Type: enemies.Shakal},
		{Gate: grid.GateW, Type: enemies.Shakal},
		{Gate: grid.GateW, Type: enemies.Shakal},
		{Gate: grid.GateNW, Type: enemies.Shakal},
	}}
	samples := []float64{0.99, 0}
	draws := 0
	s.random = func() float64 {
		require.Less(t, draws, len(samples))
		value := samples[draws]
		draws++
		return value
	}
	west, east := posts.PostWest, posts.PostEast
	s.energy[west] = 2*game.BarricadeCost + game.ScoutCost
	require.True(t, applyShiftCommand(t, s, west, game.PlaceBarricade{Gate: grid.GateW}).SnapshotChanged)
	require.True(t, applyShiftCommand(t, s, west, game.ScoutGate{Gate: grid.GateW}).SnapshotChanged)
	require.True(t, applyShiftCommand(t, s, east, game.ScoutGate{Gate: grid.GateNW}).SnapshotChanged)
	s.Tick(3200 * time.Millisecond)

	// У баррикады остаётся туша, к СЗ идёт половина из четырёх шакалов плюс свой.
	before := s.Snapshot(west).GateIntel
	assert.Equal(t, game.GateIntel{EstimateEnemies: 1, MainAttack: true}, before[grid.GateW])
	assert.Equal(t, game.GateIntel{EstimateEnemies: 2}, before[grid.GateNW])

	require.True(t, applyShiftCommand(t, s, west, game.PlaceBarricade{Gate: grid.GateNW}).SnapshotChanged)
	after := s.Snapshot(west).GateIntel
	assert.Equal(t, game.GateIntel{EstimateEnemies: 7, MainAttack: true}, after[grid.GateW])
	assert.Equal(t, game.GateIntel{}, after[grid.GateNW])
	assert.Equal(t, 2, draws)
}

func TestScoutRevunLossFollowsBarricadeRouting(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		gate   grid.GateID
		random float64
		want   game.GateIntel
	}{
		{name: "дрон теряется на обходном маршруте", gate: grid.GateNW, random: 0.49, want: game.GateIntel{DroneLost: true}},
		{name: "дрон выживает на границе вероятности", gate: grid.GateNW, random: 0.5, want: game.GateIntel{EstimateEnemies: 1}},
		{name: "ревун ушёл от закрытых ворот", gate: grid.GateW, random: 0.49, want: game.GateIntel{MainAttack: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := startBuildingTestShift(t, game.ModeCoop)
			s.nightPlan = enemies.Plan{MainGate: grid.GateW, Spawns: []enemies.Spawn{
				{Gate: grid.GateW, Type: enemies.Revun},
			}}
			s.random = func() float64 { return tc.random }
			post := posts.PostWest
			require.True(t, applyShiftCommand(t, s, post, game.PlaceBarricade{Gate: grid.GateW}).SnapshotChanged)
			require.True(t, applyShiftCommand(t, s, post, game.ScoutGate{Gate: tc.gate}).SnapshotChanged)
			update := s.Tick(3200 * time.Millisecond)

			assert.Equal(t, map[grid.GateID]game.GateIntel{tc.gate: tc.want}, s.Snapshot(post).GateIntel)
			report := assertScoutReport(t, update, post)
			if tc.want.DroneLost {
				assert.Contains(t, report.Text, "Связь с дроном потеряна")
			}
		})
	}
}

func assertScoutReport(t *testing.T, update Update, post posts.Post) game.RadioEvent {
	t.Helper()
	assert.Empty(t, update.Events)
	assert.Empty(t, update.PostEvents[posts.OtherPost(post)])
	var reports []game.RadioEvent
	for _, event := range update.PostEvents[post] {
		if report, ok := event.(game.RadioEvent); ok && report.From == game.RadioDrone {
			reports = append(reports, report)
		}
	}
	require.Len(t, reports, 1)
	return reports[0]
}
