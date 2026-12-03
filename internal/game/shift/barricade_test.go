package shift

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
)

func TestBarricadePlacementAndRelocation(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	s.energy[game.PostWest] = 2*game.BarricadeCost - 1
	place := game.PlaceBarricade{Gate: grid.GateE}
	update := applyShiftCommand(t, s, game.PostWest, place)
	require.True(t, update.SnapshotChanged)
	before := s.Snapshot(game.PostWest)
	assert.Equal(t, game.BarricadeCost-1, before.Energy)
	want := game.BarricadeView{Gate: grid.GateE, Owner: game.PostWest, HP: game.BarricadeHP, MaxHP: game.BarricadeHP}
	assert.Equal(t, []game.BarricadeView{want}, before.Barricades)
	assert.Equal(t, before.Barricades, s.Snapshot(game.PostEast).Barricades)
	require.Len(t, update.PostEvents[game.PostEast], 1)
	radio, ok := update.PostEvents[game.PostEast][0].(game.RadioEvent)
	require.True(t, ok)
	assert.Contains(t, radio.Text, "закрыл ваши ворота В.")
	assert.Empty(t, update.PostEvents[game.PostWest])

	update = applyShiftCommand(t, s, game.PostWest, place)
	assert.False(t, update.SnapshotChanged)
	assert.Equal(t, []game.Event{game.FlashEvent{Text: "Ворота В уже закрыты. Баррикада целая."}}, update.Reply)

	move := game.PlaceBarricade{Gate: grid.GateW}
	update = applyShiftCommand(t, s, game.PostWest, move)
	assert.False(t, update.SnapshotChanged)
	assert.Equal(t, before.Barricades, s.Snapshot(game.PostWest).Barricades)
	assert.Equal(t, before.Energy, s.Snapshot(game.PostWest).Energy)

	s.energy[game.PostWest] = game.BarricadeCost
	update = applyShiftCommand(t, s, game.PostWest, move)
	require.True(t, update.SnapshotChanged)
	after := s.Snapshot(game.PostWest)
	assert.Zero(t, after.Energy)
	want.Gate = grid.GateW
	assert.Equal(t, []game.BarricadeView{want}, after.Barricades)
}

func TestBarricadeRepairAndDemolition(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	place := game.PlaceBarricade{Gate: grid.GateW}
	require.True(t, applyShiftCommand(t, s, game.PostWest, place).SnapshotChanged)
	s.barricades[place.Gate].HP = 100
	s.energy[game.PostEast] = 6
	update := applyShiftCommand(t, s, game.PostEast, place)
	assert.False(t, update.SnapshotChanged)
	assert.Equal(t, []game.Event{game.FlashEvent{Text: "На ремонт баррикады нужно 7 ⚡."}}, update.Reply)
	assert.InDelta(t, 100, s.Snapshot(game.PostEast).Barricades[0].HP, 0)
	assert.Equal(t, 6, s.Snapshot(game.PostEast).Energy)

	s.energy[game.PostEast] = 7
	require.True(t, applyShiftCommand(t, s, game.PostEast, place).SnapshotChanged)
	repaired := s.Snapshot(game.PostEast)
	assert.Zero(t, repaired.Energy)
	assert.Equal(t, []game.BarricadeView{{
		Gate: place.Gate, Owner: game.PostWest, HP: game.BarricadeHP, MaxHP: game.BarricadeHP,
	}}, repaired.Barricades)

	cell := grid.GateCells[place.Gate][0]
	demolish := game.Demolish{X: cell.X, Y: cell.Y}
	for _, cmd := range []game.Command{game.RemoveBarricade(place), demolish} {
		update = applyShiftCommand(t, s, game.PostEast, cmd)
		assert.False(t, update.SnapshotChanged)
		assert.Equal(t, []game.Event{game.FlashEvent{Text: "Разобрать можно только свою баррикаду."}}, update.Reply)
	}
	s.barricades[place.Gate].HP = 100
	before := s.Snapshot(game.PostWest).Energy
	require.True(t, applyShiftCommand(t, s, game.PostWest, demolish).SnapshotChanged)
	after := s.Snapshot(game.PostWest)
	assert.Empty(t, after.Barricades)
	assert.Equal(t, before+6, after.Energy)
}

func TestBarricadeRemovalReopensGateForNextSpawn(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	applyShiftCommand(t, s, game.PostWest, game.StartNight{})
	gate := grid.GateW
	require.True(t, applyShiftCommand(t, s, game.PostWest, game.PlaceBarricade{Gate: gate}).SnapshotChanged)
	s.pendingSpawns = []enemies.Spawn{
		{At: time.Second, Type: enemies.Shakal, Gate: gate},
		{At: 2 * time.Second, Type: enemies.Shakal, Gate: gate},
	}
	s.Tick(time.Second)
	require.Len(t, s.enemies, 1)
	assert.Contains(t, grid.NeighboringGates[gate], s.enemies[0].Gate)

	before := s.Snapshot(game.PostWest).Energy
	remove := game.RemoveBarricade{Gate: gate}
	require.True(t, applyShiftCommand(t, s, game.PostWest, remove).SnapshotChanged)
	assert.Equal(t, before+10, s.Snapshot(game.PostWest).Energy)
	assert.Empty(t, applyShiftCommand(t, s, game.PostWest, remove))
	s.Tick(time.Second)
	require.Len(t, s.enemies, 2)
	assert.Equal(t, gate, s.enemies[1].Gate)
}
