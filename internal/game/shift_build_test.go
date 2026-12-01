package game

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShift_BuildAndDemolish(t *testing.T) {
	t.Parallel()
	for _, mode := range []Mode{ModeSolo, ModeCoop} {
		t.Run(string(mode), func(t *testing.T) {
			t.Parallel()
			s := startBuildingTestShift(t, mode)
			before := s.Snapshot(PostWest)
			require.Len(t, before.Buildings, 8)
			var diesels []Post
			east := make(map[Cell]BuildingType)
			for _, b := range before.Buildings {
				if b.Type == BuildingDiesel {
					diesels = append(diesels, b.Post)
					wantCell := DieselPos[b.Post]
					assert.Equal(t, wantCell, Cell{X: b.X, Y: b.Y})
				} else {
					assert.Equal(t, PostEast, b.Post)
					east[Cell{X: b.X, Y: b.Y}] = b.Type
				}
				assert.Positive(t, b.HP)
				assert.InDelta(t, b.MaxHP, b.HP, 0)
			}
			assert.ElementsMatch(t, []Post{PostWest, PostEast}, diesels)
			assert.Equal(t, map[Cell]BuildingType{
				{X: 20, Y: 4}: BuildingRadar, {X: 20, Y: 15}: BuildingRadar,
				{X: 19, Y: 6}: BuildingTurret, {X: 19, Y: 13}: BuildingTurret,
				{X: 23, Y: 9}: BuildingTurret, {X: 23, Y: 11}: BuildingTurret,
			}, east)
			assert.Equal(t, byte('2'), before.Visibility[CellIndex(20, 5)])
			assert.Equal(t, byte('1'), s.Snapshot(PostEast).Visibility[CellIndex(20, 5)])

			require.True(t, applyShiftCommand(t, s, PostWest, Build{BuildingType: BuildingRadar, X: 20, Y: 5}).SnapshotChanged)
			built := s.Snapshot(PostWest)
			assert.Len(t, built.Buildings, 9)
			assert.Equal(t, before.Energy-15, built.Energy)
			assertBuildDenied(t, s, 20, 5, "Клетка занята.")
			assertBuildDenied(t, s, 0, 5, "На краю карты строить нельзя: там ворота.")
			assertBuildDenied(t, s, 1, 1, "Здесь темно: радар сюда не достаёт.")
			assert.Empty(t, applyShiftCommand(t, s, PostWest, Build{BuildingType: BuildingDiesel, X: 12, Y: 9}))
			assert.NotEmpty(t, applyShiftCommand(t, s, PostWest, Demolish{X: 20, Y: 4}).Reply)
			assert.Equal(t, built, s.Snapshot(PostWest))

			require.True(t, applyShiftCommand(t, s, PostWest, Demolish{X: 20, Y: 5}).SnapshotChanged)
			after := s.Snapshot(PostWest)
			assert.Equal(t, before.Buildings, after.Buildings)
			assert.Equal(t, built.Energy+7, after.Energy)
		})
	}
}

func TestShift_BuildRefusalPriority(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, ModeSolo)
	s.energy[PostWest] = 0
	before := s.Snapshot(PostWest)

	assertBuildDenied(t, s, 0, 5, "На краю карты строить нельзя: там ворота.")
	assertBuildDenied(t, s, 20, 4, "Клетка занята.")
	assertBuildDenied(t, s, 1, 1, "Здесь темно: радар сюда не достаёт.")
	assertBuildDenied(t, s, 20, 5, "Не хватает энергии: нужно 15 ⚡.")
	assert.Equal(t, before, s.Snapshot(PostWest))
}

func TestShift_RadarJammingAndFonDuringNight(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, ModeSolo)
	applyShiftCommand(t, s, PostWest, StartNight{})
	eastRadar := Cell{X: 20, Y: 4}
	otherRadar := Cell{X: 20, Y: 15}
	before := s.Snapshot(PostEast)
	assert.Equal(t, byte('1'), before.Visibility[CellIndex(20, 5)])
	assert.Equal(t, byte('1'), before.Visibility[CellIndex(20, 14)])

	center := eastRadar.center()
	revun := &Enemy{Type: EnemyRevun, X: center.X + JamRadius, Y: center.Y}
	s.enemies = []*Enemy{revun}
	s.Tick(time.Second)
	jammed := s.Snapshot(PostEast)
	assert.True(t, jammed.EtherNoise)
	assert.True(t, jammed.ChannelJammed)
	assert.False(t, jammed.CoreJammed)
	assert.Equal(t, byte('0'), jammed.Visibility[CellIndex(20, 5)])
	assert.Equal(t, byte('1'), jammed.Visibility[CellIndex(20, 14)])
	for _, b := range jammed.Buildings {
		cell := Cell{X: b.X, Y: b.Y}
		if cell == eastRadar || cell == otherRadar {
			assert.Equal(t, cell == eastRadar, b.Jammed)
		}
	}

	revun.Dead = true
	s.Tick(time.Millisecond)
	after := s.Snapshot(PostEast)
	require.Equal(t, PhaseNight, after.Phase)
	assert.True(t, after.EtherNoise)
	assert.True(t, after.ChannelJammed)
	assert.Equal(t, byte('1'), after.Visibility[CellIndex(20, 5)])

	s.Tick(FonAfter - time.Nanosecond)
	almost := s.Snapshot(PostEast)
	assert.True(t, almost.EtherNoise)
	assert.True(t, almost.ChannelJammed)
	s.Tick(time.Nanosecond)
	restored := s.Snapshot(PostEast)
	assert.False(t, restored.EtherNoise)
	assert.False(t, restored.ChannelJammed)
}

func TestShift_RevunJammingAndFonAtDawn(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, ModeSolo)
	applyShiftCommand(t, s, PostWest, StartNight{})
	s.enemies = []*Enemy{{Type: EnemyRevun, X: CoreX - JamRadius, Y: CoreY}}
	s.Tick(time.Second)

	jammed := s.Snapshot(PostWest)
	assert.True(t, jammed.EtherNoise)
	assert.True(t, jammed.ChannelJammed)
	assert.True(t, jammed.CoreJammed)
	assert.Equal(t, byte('0'), jammed.Visibility[CellIndex(12, 9)])
	assertBuildDenied(t, s, 20, 5, "Канал данных заглушен: эту клетку сейчас не видно.")
	assertBuildDenied(t, s, 1, 1, "Здесь темно: радар сюда не достаёт.")

	s.Tick(NightSeconds * time.Second)
	dawn := s.Snapshot(PostWest)
	assert.Equal(t, PhaseReport, dawn.Phase)
	assert.False(t, dawn.CoreJammed)
	assert.True(t, dawn.EtherNoise)
	assert.True(t, dawn.ChannelJammed)

	s.Tick(FonAfter - time.Nanosecond)
	assert.True(t, s.Snapshot(PostWest).ChannelJammed)
	require.True(t, s.Tick(time.Nanosecond).SnapshotChanged)
	assert.False(t, s.Snapshot(PostWest).ChannelJammed)
	assert.False(t, s.Snapshot(PostWest).EtherNoise)
}

func TestShift_WorkingRelayKeepsDataChannel(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, ModeSolo)
	applyShiftCommand(t, s, PostWest, StartNight{})
	for _, cell := range []Cell{{11, 9}, {20, 5}} {
		require.True(t, applyShiftCommand(t, s, PostWest, Build{BuildingType: BuildingRelay, X: cell.X, Y: cell.Y}).SnapshotChanged)
	}
	s.enemies = []*Enemy{{Type: EnemyRevun, X: 11.5, Y: 9.5}}
	s.Tick(time.Second)

	view := s.Snapshot(PostWest)
	assert.False(t, view.ChannelJammed)
	assert.False(t, view.EtherNoise)
	var relays []BuildingView
	for _, b := range view.Buildings {
		if b.Type == BuildingRelay {
			relays = append(relays, b)
		}
	}
	require.Len(t, relays, 2)
	assert.False(t, relays[0].Jammed)
	assert.True(t, relays[1].Jammed)
}

func TestShift_EnergyRequestCreditsRequesterOnce(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, ModeSolo)
	s.energyRequests = []EnergyRequest{{ID: 1, From: PostEast, To: PostWest, Type: BuildingRadar, Cost: 15}}
	before := s.Snapshot(PostWest)
	require.Len(t, before.EnergyRequests, 1)
	assert.Empty(t, s.Snapshot(PostEast).EnergyRequests)

	cmd := FulfillEnergyRequest{RequestID: 1}
	require.True(t, applyShiftCommand(t, s, PostWest, cmd).SnapshotChanged)
	after := s.Snapshot(PostWest)
	assert.Equal(t, before.Energy-15, after.Energy)
	assert.Equal(t, before.MateEnergy+15, after.MateEnergy)
	assert.Empty(t, after.EnergyRequests)
	assert.Empty(t, applyShiftCommand(t, s, PostWest, cmd))
	assert.Equal(t, after, s.Snapshot(PostWest))
}

func startBuildingTestShift(t *testing.T, mode Mode) *Shift {
	t.Helper()
	s := NewShift(mode)
	s.SetConnected(PostWest, true)
	if mode == ModeCoop {
		_, err := s.JoinGuest()
		require.NoError(t, err)
		s.SetConnected(PostEast, true)
		applyShiftCommand(t, s, PostEast, SetReady{Ready: true})
	}
	update := applyShiftCommand(t, s, PostWest, SetReady{Ready: true})
	if mode == ModeCoop {
		update = s.Tick(lobbyCountdown)
	}
	require.True(t, update.SnapshotChanged)
	applyShiftCommand(t, s, PostWest, CompleteBriefing{})
	if mode == ModeCoop {
		applyShiftCommand(t, s, PostEast, CompleteBriefing{})
	}
	require.Equal(t, PhaseDay, s.Phase())
	return s
}

func assertBuildDenied(t *testing.T, s *Shift, x, y int, text string) {
	t.Helper()
	update := applyShiftCommand(t, s, PostWest, Build{BuildingType: BuildingRadar, X: x, Y: y})
	assert.False(t, update.SnapshotChanged)
	assert.Equal(t, []Event{FlashEvent{Text: text}}, update.Reply)
}
