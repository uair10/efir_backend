package shift

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uair10/efir_backend/internal/game/posts"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
)

func TestShift_BuildAndDemolish(t *testing.T) {
	t.Parallel()
	for _, mode := range []game.Mode{game.ModeSolo, game.ModeCoop} {
		t.Run(string(mode), func(t *testing.T) {
			t.Parallel()
			s := startBuildingTestShift(t, mode)
			before := s.Snapshot(posts.PostWest)
			require.Len(t, before.Buildings, 8)
			var diesels []posts.Post
			east := make(map[grid.Cell]buildings.Type)
			for _, b := range before.Buildings {
				if b.Type == buildings.Diesel {
					diesels = append(diesels, b.Post)
					wantCell := buildings.DieselPos[b.Post]
					assert.Equal(t, wantCell, grid.Cell{X: b.X, Y: b.Y})
				} else {
					assert.Equal(t, posts.PostEast, b.Post)
					east[grid.Cell{X: b.X, Y: b.Y}] = b.Type
				}
				assert.Positive(t, b.HP)
				assert.InDelta(t, b.MaxHP, b.HP, 0)
			}
			assert.ElementsMatch(t, []posts.Post{posts.PostWest, posts.PostEast}, diesels)
			assert.Equal(t, map[grid.Cell]buildings.Type{
				{X: 20, Y: 4}: buildings.Radar, {X: 20, Y: 15}: buildings.Radar,
				{X: 19, Y: 6}: buildings.Turret, {X: 19, Y: 13}: buildings.Turret,
				{X: 23, Y: 9}: buildings.Turret, {X: 23, Y: 11}: buildings.Turret,
			}, east)
			assert.Equal(t, byte('2'), before.Visibility[grid.CellIndex(20, 5)])
			assert.Equal(t, byte('1'), s.Snapshot(posts.PostEast).Visibility[grid.CellIndex(20, 5)])

			require.True(t, applyShiftCommand(t, s, posts.PostWest, game.Build{BuildingType: buildings.Radar, X: 20, Y: 5}).SnapshotChanged)
			built := s.Snapshot(posts.PostWest)
			assert.Len(t, built.Buildings, 9)
			assert.Equal(t, before.Energy-15, built.Energy)
			assertBuildDenied(t, s, 20, 5, "Клетка занята.")
			assertBuildDenied(t, s, 0, 5, "На краю карты строить нельзя: там ворота.")
			assertBuildDenied(t, s, 1, 1, "Здесь темно: радар сюда не достаёт.")
			assert.Empty(t, applyShiftCommand(t, s, posts.PostWest, game.Build{BuildingType: buildings.Diesel, X: 12, Y: 9}))
			assert.NotEmpty(t, applyShiftCommand(t, s, posts.PostWest, game.Demolish{X: 20, Y: 4}).Reply)
			assert.Equal(t, built, s.Snapshot(posts.PostWest))

			require.True(t, applyShiftCommand(t, s, posts.PostWest, game.Demolish{X: 20, Y: 5}).SnapshotChanged)
			after := s.Snapshot(posts.PostWest)
			assert.Equal(t, before.Buildings, after.Buildings)
			assert.Equal(t, built.Energy+7, after.Energy)
		})
	}
}

func TestShift_BuildRefusalPriority(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	s.energy[posts.PostWest] = 0
	before := s.Snapshot(posts.PostWest)

	assertBuildDenied(t, s, 0, 5, "На краю карты строить нельзя: там ворота.")
	assertBuildDenied(t, s, 20, 4, "Клетка занята.")
	assertBuildDenied(t, s, 1, 1, "Здесь темно: радар сюда не достаёт.")
	assertBuildDenied(t, s, 20, 5, "Не хватает энергии: нужно 15 ⚡.")
	assert.Equal(t, before, s.Snapshot(posts.PostWest))
}

func TestShift_RadarJammingAndFonDuringNight(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	eastRadar := grid.Cell{X: 20, Y: 4}
	otherRadar := grid.Cell{X: 20, Y: 15}
	before := s.Snapshot(posts.PostEast)
	assert.Equal(t, byte('1'), before.Visibility[grid.CellIndex(20, 5)])
	assert.Equal(t, byte('1'), before.Visibility[grid.CellIndex(20, 14)])

	center := eastRadar.Center()
	revun := &enemies.Enemy{Type: enemies.Revun, X: center.X + enemies.JamRadius, Y: center.Y}
	s.pendingSpawns = nil
	s.enemies = []*enemies.Enemy{revun}
	s.recomputeVision()
	jammed := s.Snapshot(posts.PostEast)
	assert.True(t, jammed.EtherNoise)
	assert.True(t, jammed.ChannelJammed)
	assert.False(t, jammed.CoreJammed)
	assert.Equal(t, byte('0'), jammed.Visibility[grid.CellIndex(20, 5)])
	assert.Equal(t, byte('1'), jammed.Visibility[grid.CellIndex(20, 14)])
	for _, b := range jammed.Buildings {
		cell := grid.Cell{X: b.X, Y: b.Y}
		if cell == eastRadar || cell == otherRadar {
			assert.Equal(t, cell == eastRadar, b.Jammed)
		}
	}

	revun.Dead = true
	s.Tick(time.Millisecond)
	after := s.Snapshot(posts.PostEast)
	require.Equal(t, game.PhaseNight, after.Phase)
	assert.True(t, after.EtherNoise)
	assert.True(t, after.ChannelJammed)
	assert.Equal(t, byte('1'), after.Visibility[grid.CellIndex(20, 5)])

	s.Tick(fonAfter/game.CalmSpeed - time.Nanosecond)
	almost := s.Snapshot(posts.PostEast)
	assert.True(t, almost.EtherNoise)
	assert.True(t, almost.ChannelJammed)
	s.Tick(time.Nanosecond)
	restored := s.Snapshot(posts.PostEast)
	assert.False(t, restored.EtherNoise)
	assert.False(t, restored.ChannelJammed)
}

func TestShift_RevunJammingAndFonAtDawn(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	s.enemies = []*enemies.Enemy{{Type: enemies.Revun, X: grid.CoreX - enemies.JamRadius, Y: grid.CoreY}}
	s.Tick(time.Second)

	jammed := s.Snapshot(posts.PostWest)
	assert.True(t, jammed.EtherNoise)
	assert.True(t, jammed.ChannelJammed)
	assert.True(t, jammed.CoreJammed)
	assert.Equal(t, byte('0'), jammed.Visibility[grid.CellIndex(12, 9)])
	assertBuildDenied(t, s, 20, 5, "Канал данных заглушен: эту клетку сейчас не видно.")
	assertBuildDenied(t, s, 1, 1, "Здесь темно: радар сюда не достаёт.")

	s.pendingSpawns = nil
	s.Tick(game.NightSeconds * time.Second)
	dawn := s.Snapshot(posts.PostWest)
	assert.Equal(t, game.PhaseReport, dawn.Phase)
	assert.False(t, dawn.CoreJammed)
	assert.True(t, dawn.EtherNoise)
	assert.True(t, dawn.ChannelJammed)

	s.Tick(fonAfter - time.Nanosecond)
	assert.True(t, s.Snapshot(posts.PostWest).ChannelJammed)
	require.True(t, s.Tick(time.Nanosecond).SnapshotChanged)
	assert.False(t, s.Snapshot(posts.PostWest).ChannelJammed)
	assert.False(t, s.Snapshot(posts.PostWest).EtherNoise)
}

func TestShift_WorkingRelayKeepsDataChannel(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	near := grid.Cell{X: 11, Y: 9}
	far := grid.Cell{X: 20, Y: 5}
	for _, cell := range []grid.Cell{near, far} {
		require.True(t, applyShiftCommand(t, s, posts.PostWest, game.Build{BuildingType: buildings.Relay, X: cell.X, Y: cell.Y}).SnapshotChanged)
	}
	s.enemies = []*enemies.Enemy{{Type: enemies.Revun, X: 11.5, Y: 10.5}}
	s.Tick(time.Second)

	view := s.Snapshot(posts.PostWest)
	assert.False(t, view.ChannelJammed)
	assert.False(t, view.EtherNoise)
	relays := make(map[grid.Cell]bool)
	for _, b := range view.Buildings {
		if b.Type == buildings.Relay {
			relays[grid.Cell{X: b.X, Y: b.Y}] = b.Jammed
		}
	}
	assert.Equal(t, map[grid.Cell]bool{near: true, far: false}, relays)
}

func TestShift_EnergyRequestCreditsRequesterOnce(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	s.energyRequests = []game.EnergyRequest{{ID: 1, From: posts.PostEast, To: posts.PostWest, Type: buildings.Radar, Cost: 15}}
	before := s.Snapshot(posts.PostWest)
	require.Len(t, before.EnergyRequests, 1)
	assert.Empty(t, s.Snapshot(posts.PostEast).EnergyRequests)

	cmd := game.FulfillEnergyRequest{RequestID: 1}
	require.True(t, applyShiftCommand(t, s, posts.PostWest, cmd).SnapshotChanged)
	after := s.Snapshot(posts.PostWest)
	assert.Equal(t, before.Energy-15, after.Energy)
	assert.Equal(t, before.MateEnergy+15, after.MateEnergy)
	assert.Empty(t, after.EnergyRequests)
	assert.Empty(t, applyShiftCommand(t, s, posts.PostWest, cmd))
	assert.Equal(t, after, s.Snapshot(posts.PostWest))
}

func startBuildingTestShift(t *testing.T, mode game.Mode) *Shift {
	t.Helper()
	s := New(mode)
	s.SetConnected(posts.PostWest, true)
	if mode == game.ModeCoop {
		_, err := s.JoinGuest()
		require.NoError(t, err)
		s.SetConnected(posts.PostEast, true)
		applyShiftCommand(t, s, posts.PostEast, game.SetReady{Ready: true})
	}
	update := applyShiftCommand(t, s, posts.PostWest, game.SetReady{Ready: true})
	if mode == game.ModeCoop {
		update = s.Tick(lobbyCountdown)
	}
	require.True(t, update.SnapshotChanged)
	applyShiftCommand(t, s, posts.PostWest, game.CompleteBriefing{})
	if mode == game.ModeCoop {
		applyShiftCommand(t, s, posts.PostEast, game.CompleteBriefing{})
	}
	require.Equal(t, game.PhaseDay, s.Phase())
	return s
}

func assertBuildDenied(t *testing.T, s *Shift, x, y int, text string) {
	t.Helper()
	update := applyShiftCommand(t, s, posts.PostWest, game.Build{BuildingType: buildings.Radar, X: x, Y: y})
	assert.False(t, update.SnapshotChanged)
	assert.Equal(t, []game.Event{game.FlashEvent{Text: text}}, update.Reply)
}
