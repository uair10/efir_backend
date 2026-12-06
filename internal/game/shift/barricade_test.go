package shift

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uair10/efir_backend/internal/game/posts"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
)

func TestBarricadePlacementAndRelocation(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	s.energy[posts.PostWest] = 2*game.BarricadeCost - 1
	place := game.PlaceBarricade{Gate: grid.GateE}
	update := applyShiftCommand(t, s, posts.PostWest, place)
	require.True(t, update.SnapshotChanged)
	before := s.Snapshot(posts.PostWest)
	assert.Equal(t, game.BarricadeCost-1, before.Energy)
	want := game.BarricadeView{Gate: grid.GateE, Owner: posts.PostWest, HP: game.BarricadeHP, MaxHP: game.BarricadeHP}
	assert.Equal(t, []game.BarricadeView{want}, before.Barricades)
	assert.Equal(t, before.Barricades, s.Snapshot(posts.PostEast).Barricades)
	eastEvents := update.PostEvents[posts.PostEast]
	require.Len(t, eastEvents, 2)
	radio, ok := eastEvents[0].(game.RadioEvent)
	require.True(t, ok)
	assert.Equal(t, game.RadioSystem, radio.From)
	assert.Contains(t, radio.Text, "закрыл ваши ворота В.")
	assert.Equal(t, game.LogEvent{Night: 1, Time: "день", Text: radio.Text, Level: game.LogLevelInfo}, eastEvents[1])
	assert.Empty(t, update.PostEvents[posts.PostWest])

	update = applyShiftCommand(t, s, posts.PostWest, place)
	assert.False(t, update.SnapshotChanged)
	assert.Equal(t, []game.Event{game.FlashEvent{Text: "Ворота В уже закрыты. Баррикада целая."}}, update.Reply)

	move := game.PlaceBarricade{Gate: grid.GateW}
	update = applyShiftCommand(t, s, posts.PostWest, move)
	assert.False(t, update.SnapshotChanged)
	assert.Equal(t, before.Barricades, s.Snapshot(posts.PostWest).Barricades)
	assert.Equal(t, before.Energy, s.Snapshot(posts.PostWest).Energy)

	s.energy[posts.PostWest] = game.BarricadeCost
	update = applyShiftCommand(t, s, posts.PostWest, move)
	require.True(t, update.SnapshotChanged)
	after := s.Snapshot(posts.PostWest)
	assert.Zero(t, after.Energy)
	want.Gate = grid.GateW
	assert.Equal(t, []game.BarricadeView{want}, after.Barricades)
}

func TestBarricadeRepairAndDemolition(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	place := game.PlaceBarricade{Gate: grid.GateW}
	require.True(t, applyShiftCommand(t, s, posts.PostWest, place).SnapshotChanged)
	s.barricades[place.Gate].HP = 100
	s.energy[posts.PostEast] = 6
	update := applyShiftCommand(t, s, posts.PostEast, place)
	assert.False(t, update.SnapshotChanged)
	assert.Equal(t, []game.Event{game.FlashEvent{Text: "На ремонт баррикады нужно 7 ⚡."}}, update.Reply)
	assert.InDelta(t, 100, s.Snapshot(posts.PostEast).Barricades[0].HP, 0)
	assert.Equal(t, 6, s.Snapshot(posts.PostEast).Energy)

	s.energy[posts.PostEast] = 7
	require.True(t, applyShiftCommand(t, s, posts.PostEast, place).SnapshotChanged)
	repaired := s.Snapshot(posts.PostEast)
	assert.Zero(t, repaired.Energy)
	assert.Equal(t, []game.BarricadeView{{
		Gate: place.Gate, Owner: posts.PostWest, HP: game.BarricadeHP, MaxHP: game.BarricadeHP,
	}}, repaired.Barricades)

	cell := grid.GateCells[place.Gate][0]
	demolish := game.Demolish{X: cell.X, Y: cell.Y}
	for _, cmd := range []game.Command{game.RemoveBarricade(place), demolish} {
		update = applyShiftCommand(t, s, posts.PostEast, cmd)
		assert.False(t, update.SnapshotChanged)
		assert.Equal(t, []game.Event{game.FlashEvent{Text: "Разобрать можно только свою баррикаду."}}, update.Reply)
	}
	s.barricades[place.Gate].HP = 100
	before := s.Snapshot(posts.PostWest).Energy
	require.True(t, applyShiftCommand(t, s, posts.PostWest, demolish).SnapshotChanged)
	after := s.Snapshot(posts.PostWest)
	assert.Empty(t, after.Barricades)
	assert.Equal(t, before+6, after.Energy)
}

func TestBarricadeRemovalReopensGateForNextSpawn(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	gate := grid.GateW
	require.True(t, applyShiftCommand(t, s, posts.PostWest, game.PlaceBarricade{Gate: gate}).SnapshotChanged)
	s.pendingSpawns = []enemies.Spawn{
		{At: time.Second, Type: enemies.Shakal, Gate: gate},
		{At: 2 * time.Second, Type: enemies.Shakal, Gate: gate},
	}
	s.Tick(time.Second)
	require.Len(t, s.enemies, 1)
	assert.Contains(t, grid.NeighboringGates[gate], s.enemies[0].Gate)

	before := s.Snapshot(posts.PostWest).Energy
	remove := game.RemoveBarricade{Gate: gate}
	require.True(t, applyShiftCommand(t, s, posts.PostWest, remove).SnapshotChanged)
	assert.Equal(t, before+10, s.Snapshot(posts.PostWest).Energy)
	assert.Empty(t, applyShiftCommand(t, s, posts.PostWest, remove))
	s.Tick(time.Second)
	require.Len(t, s.enemies, 2)
	assert.Equal(t, gate, s.enemies[1].Gate)
}
