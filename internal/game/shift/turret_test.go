package shift

import (
	"slices"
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

func TestNightTurretPrioritizesPathToCore(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	turret := s.addBuilding(posts.PostWest, buildings.Turret, 11, 10)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	s.pendingSpawns = nil
	nearTurret := &enemies.Enemy{ID: 1, Type: enemies.Shakal, X: 12.5, Y: 10.5, HP: 24, AtCore: true}
	nearCore := &enemies.Enemy{ID: 2, Type: enemies.Shakal, X: 13.5, Y: 10.5, HP: 24, AtCore: true}
	outOfRange := &enemies.Enemy{ID: 3, Type: enemies.Shakal, X: 15.5, Y: 10.5, HP: 24, AtCore: true}
	s.enemies = []*enemies.Enemy{nearTurret, nearCore, outOfRange}

	update := s.Tick(combatStep)
	assert.InDelta(t, 24, nearTurret.HP, 0)
	assert.InDelta(t, 24, outOfRange.HP, 0)
	assert.InDelta(t, 18, nearCore.HP, 0)
	assert.Equal(t, time.Duration(enemies.HitByTurret), nearCore.Hit)
	shot := game.ShotEvent{X1: 11.5, Y1: 10.5, X2: 13.5, Y2: 10.5, Post: posts.PostWest}
	assert.Equal(t, []game.Event{shot, game.SoundEvent{Name: game.SoundShot, X: &turret.X, Mine: true}}, update.PostEvents[posts.PostWest])
	assert.Equal(t, []game.Event{shot, game.SoundEvent{Name: game.SoundShot, X: &turret.X}}, update.PostEvents[posts.PostEast])
	assert.NotContains(t, update.Events, shot)

	s.Tick(time.Duration(enemies.HitByTurret))
	assert.Zero(t, nearCore.Hit)
	s.Tick(buildings.TurretRate - time.Duration(enemies.HitByTurret) - time.Nanosecond)
	assert.InDelta(t, 18, nearCore.HP, 0)
	s.Tick(time.Nanosecond)
	assert.InDelta(t, 12, nearCore.HP, 0)
}

func TestNightTurretCannotUseJammedMateVision(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	s.addBuilding(posts.PostWest, buildings.Turret, 8, 5)
	s.addBuilding(posts.PostEast, buildings.Radar, 2, 5)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	s.pendingSpawns = nil
	target := &enemies.Enemy{ID: 1, Type: enemies.Shakal, X: 6.5, Y: 5.5, HP: 24, AtCore: true}
	revun := &enemies.Enemy{ID: 2, Type: enemies.Revun, X: 25.5, Y: 15.5, HP: 30, AtCore: true}
	s.enemies = []*enemies.Enemy{target, revun}

	update := s.Tick(combatStep)
	west, east := s.Snapshot(posts.PostWest), s.Snapshot(posts.PostEast)
	require.True(t, west.ChannelJammed)
	isTarget := func(enemy game.EnemyView) bool { return enemy.ID == target.ID }
	require.False(t, slices.ContainsFunc(west.Enemies, isTarget))
	require.True(t, slices.ContainsFunc(east.Enemies, isTarget))
	assert.InDelta(t, 24, target.HP, 0)
	assert.Empty(t, update.PostEvents)
}

func TestNightTurretKillLastRevunLeavesTwentySecondsOfNoise(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	turret := s.addBuilding(posts.PostWest, buildings.Turret, 8, 5)
	// Цель видна своему радару, но находится вне радиуса его глушения.
	s.addBuilding(posts.PostWest, buildings.Radar, 1, 5)
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
	s.pendingSpawns = nil
	s.enemies = []*enemies.Enemy{{Type: enemies.Revun, X: 6.5, Y: 5.5, HP: 6, AtCore: true}}

	update := s.Tick(combatStep)
	assert.Empty(t, s.enemies)
	assert.Equal(t, 1, turret.Kills)
	assert.Equal(t, 1, turret.NightKills)
	assert.Equal(t, 1, s.stats.Kills[posts.PostWest])
	assert.Zero(t, s.stats.Kills[posts.PostEast])
	assert.Contains(t, update.Events, game.RadioEvent{From: game.RadioSystem, Text: "Ревун уничтожен. Вой стих."})
	square := grid.SquareName(turret.X, turret.Y)
	line := " " + square + " › ревун " + enemies.Specs[enemies.Revun].DestroyedText + "."
	ownLog := game.LogEvent{Night: 1, Time: game.GameTime(combatStep.Seconds()), Text: "Турель" + line, Level: game.LogLevelInfo}
	mateLog := ownLog
	mateLog.Text = "Турель нап." + line
	assert.Equal(t, []game.Event{
		game.ShotEvent{X1: 8.5, Y1: 5.5, X2: 6.5, Y2: 5.5, Post: posts.PostWest},
		game.SoundEvent{Name: game.SoundShot, X: &turret.X, Mine: true},
		ownLog,
	}, update.PostEvents[posts.PostWest])
	assert.Equal(t, []game.Event{mateLog}, update.PostEvents[posts.PostEast])

	s.Tick(5*time.Second - time.Nanosecond)
	view := s.Snapshot(posts.PostWest)
	assert.True(t, view.EtherNoise)
	assert.True(t, view.ChannelJammed)
	s.Tick(time.Nanosecond)
	view = s.Snapshot(posts.PostWest)
	assert.False(t, view.EtherNoise)
	assert.False(t, view.ChannelJammed)
}
