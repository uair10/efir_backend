package shift

import (
	"math"
	"strings"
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

func TestNightBarricadeDivertsAndBreaches(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	require.True(t, applyShiftCommand(t, s, posts.PostWest, game.PlaceBarricade{Gate: grid.GateW}).SnapshotChanged)
	s.pendingSpawns = []enemies.Spawn{
		{At: time.Second, Type: enemies.Shakal, Gate: grid.GateW},
		{At: time.Second, Type: enemies.Tusha, Gate: grid.GateW},
		{At: time.Second, Type: enemies.Tusha, Gate: grid.GateW},
	}
	spawn := s.Tick(time.Second)
	require.Len(t, s.enemies, 3)
	assert.Contains(t, grid.NeighboringGates[grid.GateW], s.enemies[0].Gate)
	assert.Equal(t, grid.GateW, s.enemies[1].Gate)
	assert.Equal(t, grid.GateW, s.enemies[1].BreachGate)
	assert.NotEqual(t, s.enemies[1].CurrentCell(), s.enemies[2].CurrentCell())
	assert.Len(t, spawn.PostEvents[posts.PostWest], 1)
	assert.Empty(t, spawn.PostEvents[posts.PostEast])
	assert.Equal(t, 1, logsContaining(spawn.Events, "Туша ломится"))
	assert.Equal(t, 1, logsContaining(spawn.Events, "Ворота З: первые отметки"))

	s.Tick(250 * time.Millisecond)
	assert.InDelta(t, game.BarricadeHP-12, s.Snapshot(posts.PostWest).Barricades[0].HP, 1e-9)
	update := s.Tick(3 * time.Second)
	assert.Empty(t, s.Snapshot(posts.PostWest).Barricades)
	assert.Equal(t, 1, logsContaining(update.Events, "Туша проломила баррикаду"))
	cells := grid.GateCells[grid.GateW]
	cell := cells[len(cells)/2]
	center := cell.Center()
	assert.Contains(t, update.Events, game.FXEvent{FX: game.EffectBoom, X: center.X, Y: center.Y})
	assert.Contains(t, update.Events, game.SoundEvent{Name: game.SoundDestroyed, X: &cell.X})
	assert.Contains(t, update.Events, game.RadioEvent{From: game.RadioSystem, Text: "Баррикада З проломлена. Ворота открыты."})
	assert.Empty(t, s.pendingSpawns)
}

func TestNightAccelerationBoundary(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	s.pendingSpawns = []enemies.Spawn{{At: 8 * time.Second, Type: enemies.Shakal, Gate: grid.GateW}}
	assert.True(t, s.Snapshot(posts.PostWest).NightAccelerated)

	s.Tick(time.Second)
	exactlyFour := s.Snapshot(posts.PostWest)
	assert.InDelta(t, 4, exactlyFour.NightSecondsElapsed, 1e-9)
	assert.False(t, exactlyFour.NightAccelerated)
	s.Tick(4 * time.Second)
	require.Empty(t, s.pendingSpawns)
	require.Len(t, s.enemies, 1)
	assert.False(t, s.Snapshot(posts.PostWest).NightAccelerated)
	assert.InDelta(t, 0.5, s.enemies[0].X, 0)
	s.enemies[0].Dead = true
	s.Tick(time.Nanosecond)
	assert.True(t, s.Snapshot(posts.PostWest).NightAccelerated)
}

func TestNightShakalDamageAndDefeat(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	s.pendingSpawns = nil
	s.enemies = []*enemies.Enemy{{Type: enemies.Shakal, AtCore: true}}
	update := s.Tick(10 * time.Second)
	assert.Contains(t, update.Events, game.CoreHitEvent{})
	assert.InDelta(t, 75, s.Snapshot(posts.PostWest).CoreHP, 1e-9)

	s.coreHP = 0.125
	s.nightElapsed = nightDuration - combatStep
	energy := s.Snapshot(posts.PostWest).Energy
	update = s.Tick(time.Second)
	assert.Equal(t, game.PhaseEnd, s.Phase())
	assert.Zero(t, s.Snapshot(posts.PostWest).CoreHP)
	assert.Equal(t, energy, s.Snapshot(posts.PostWest).Energy)
	for _, post := range []posts.Post{posts.PostWest, posts.PostEast} {
		report, ok := s.Report(post)
		require.True(t, ok)
		assert.Equal(t, "МАЯК ПОГАС", report.Title)
		assert.True(t, report.Final)
		assert.Equal(t, []game.Event{report}, update.PostEvents[post])
	}
	assert.Empty(t, s.Tick(time.Second))
}

func TestNightRetreatAndBuildOnEnemy(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	s.pendingSpawns = nil
	s.nightElapsed = nightDuration - time.Nanosecond
	cell := grid.Cell{X: 13, Y: 9}
	center := cell.Center()
	s.enemies = []*enemies.Enemy{{Type: enemies.Shakal, X: center.X, Y: center.Y, HP: 24}}
	s.energy[posts.PostWest] = 0
	assertBuildDenied(t, s, cell.X, cell.Y, "На клетке мутант.")
	s.Tick(time.Nanosecond)
	assert.Equal(t, game.PhaseReport, s.Phase())
	assert.Empty(t, s.enemies)
	assert.Equal(t, 1, s.stats.Retreated)
	assert.Equal(t, game.DawnGain, s.Snapshot(posts.PostWest).Energy)
}

func TestNightNaryvBurstsAtBuildingAndCore(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	s.pendingSpawns = nil
	target := s.addBuilding(posts.PostWest, buildings.Turret, 12, 9)
	splash := s.addBuilding(posts.PostWest, buildings.Radar, 11, 8)
	safe := s.addBuilding(posts.PostWest, buildings.Radar, 10, 8)
	next := grid.Cell{X: target.X, Y: target.Y}
	s.enemies = []*enemies.Enemy{
		{Type: enemies.Naryv, X: 11.5, Y: 9.5, Destination: &next, Gate: grid.GateW},
		{Type: enemies.Naryv, X: 13.5, Y: 9.5, Gate: grid.GateW},
	}
	update := s.Tick(time.Second)
	assert.Empty(t, s.enemies)
	assert.Nil(t, s.buildingAt(target.X, target.Y))
	assert.InDelta(t, 10, splash.HP, 1e-9)
	assert.InDelta(t, 25, safe.HP, 1e-9)
	assert.InDelta(t, 90, s.Snapshot(posts.PostWest).CoreHP, 1e-9)
	assert.Equal(t, 1, logsContaining(update.Events, "Нарыв лопнул у ядра"))
	assert.Contains(t, update.Events, game.BuildingLostEvent{Building: *target})
}

func TestNightPlannedRevunJamsAndRetargets(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	s.nightNumber = 3
	s.planNight()
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	var revunSpawn enemies.Spawn
	for _, spawn := range s.pendingSpawns {
		if spawn.Type == enemies.Revun {
			revunSpawn = spawn
		}
	}
	require.Equal(t, posts.PostEast, grid.Gates[revunSpawn.Gate].Post)
	// Оставляем выход ревуна из плана, чтобы проверить глушение отдельно от атак на ядро.
	s.pendingSpawns = []enemies.Spawn{revunSpawn}
	eastCell := map[grid.GateID]grid.Cell{grid.GateNE: {X: 22, Y: 4}, grid.GateE: {X: 25, Y: 10}, grid.GateSE: {X: 22, Y: 15}}[revunSpawn.Gate]
	east := s.addBuilding(posts.PostEast, buildings.Relay, eastCell.X, eastCell.Y)
	west := s.addBuilding(posts.PostWest, buildings.Relay, 14, 11)
	square := grid.SquareName(east.X, east.Y)

	fromSpawn := s.Tick(revunSpawn.At/game.CalmSpeed + 4*time.Second)
	require.Len(t, s.enemies, 1)
	enemy := s.enemies[0]
	assert.Same(t, east, enemy.RelayTarget)
	assert.Equal(t, 1, logsContaining(fromSpawn.Events, "Ревун вышел из ворот"))
	assert.Contains(t, fromSpawn.PostEvents[posts.PostEast], game.RadioEvent{
		From: game.RadioSystem, Text: "Ревун идёт на ретранслятор в " + square + "!", Level: game.LogLevelAlert,
	})
	assert.Contains(t, fromSpawn.PostEvents[posts.PostWest], game.RadioEvent{
		From: game.RadioSystem, Text: "Ревун идёт на ретранслятор напарника в " + square + ".",
	})

	s.Tick(15 * time.Second)
	assert.True(t, east.Jammed)
	assert.False(t, west.Jammed)
	assert.False(t, s.Snapshot(posts.PostEast).ChannelJammed)
	require.True(t, applyShiftCommand(t, s, posts.PostEast, game.Demolish{X: east.X, Y: east.Y}).SnapshotChanged)
	s.Tick(15 * time.Second)
	assert.Same(t, west, enemy.RelayTarget)
	assert.True(t, west.Jammed)
	view := s.Snapshot(posts.PostWest)
	assert.True(t, view.EtherNoise)
	assert.True(t, view.ChannelJammed)
	require.True(t, applyShiftCommand(t, s, posts.PostWest, game.Demolish{X: west.X, Y: west.Y}).SnapshotChanged)
	s.Tick(5 * time.Second)
	assert.Nil(t, enemy.RelayTarget)
	assert.True(t, s.Snapshot(posts.PostWest).CoreJammed)
	assert.LessOrEqual(t, math.Hypot(enemy.X-grid.CoreX, enemy.Y-grid.CoreY), enemies.HoverCore)
}

func logsContaining(events []game.Event, fragment string) int {
	count := 0
	for _, event := range events {
		if entry, ok := event.(game.LogEvent); ok && strings.Contains(entry.Text, fragment) {
			count++
		}
	}
	return count
}

func TestNightBuildingDamageUsesFractionalSeconds(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	s.pendingSpawns = nil
	target := s.addBuilding(posts.PostWest, buildings.Radar, 12, 9)
	destination := grid.Cell{X: target.X, Y: target.Y}
	s.enemies = []*enemies.Enemy{{Type: enemies.Shakal, X: 11.5, Y: 9.5, Destination: &destination}}

	s.Tick(125 * time.Millisecond)
	assert.InDelta(t, 23.75, target.HP, 1e-9)
	update := s.Tick(2375 * time.Millisecond)
	assert.Zero(t, target.HP)
	assert.Nil(t, s.buildingAt(target.X, target.Y))
	assert.Contains(t, update.Events, game.BuildingLostEvent{Building: *target})
}

func TestNightClockExpiresDayMarker(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	s.Tick(2 * time.Second)
	applyShiftCommand(t, s, posts.PostWest, game.PlaceMapMarker{X: 12, Y: 9})
	before := s.gameTime
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	s.pendingSpawns = nil

	s.Tick(time.Second)
	assert.Equal(t, before+4*time.Second, s.gameTime)
	assert.InDelta(t, 4, s.Snapshot(posts.PostWest).NightSecondsElapsed, 0)
	require.Len(t, s.Snapshot(posts.PostWest).Pings, 1)
	s.Tick(500 * time.Millisecond)
	assert.Equal(t, before+pingsLife, s.gameTime)
	assert.Empty(t, s.Snapshot(posts.PostWest).Pings)
}

func TestNightBuildingLossUsesRecipientPerspective(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	s.pendingSpawns = nil
	target := s.addBuilding(posts.PostEast, buildings.Turret, 12, 9)
	cell := grid.Cell{X: target.X, Y: target.Y}
	s.enemies = []*enemies.Enemy{
		{Type: enemies.Naryv, X: 11.5, Y: 9.5, Destination: &cell, Gate: grid.GateW},
	}

	update := s.Tick(combatStep)
	assert.Contains(t, update.Events, game.BuildingLostEvent{Building: *target})
	assert.Zero(t, logsContaining(update.Events, "Потеряна постройка"))

	square := grid.SquareName(cell.X, cell.Y)
	for viewer, name := range map[posts.Post]string{
		posts.PostWest: "Турель напарника",
		posts.PostEast: "Турель",
	} {
		assert.Contains(t, update.PostEvents[viewer], game.LogEvent{
			Night: 1, Time: game.GameTime(combatStep.Seconds()),
			Text: "Потеряна постройка: " + name + ", " + square + ".", Level: game.LogLevelAlert,
		})
	}

	s.stats.Kills[posts.PostEast] = 3
	s.Tick(nightDuration)
	for viewer, kills := range map[posts.Post]string{
		posts.PostWest: "вы 0 · напарник 3",
		posts.PostEast: "вы 3 · напарник 0",
	} {
		report, ok := s.Report(viewer)
		require.True(t, ok)
		assert.Contains(t, report.Rows, game.ReportRow{Label: "Уничтожено", Value: kills})
	}
}
