package shift

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// TestShift_CoopBriefingAndEarlyNight проверяет инструктаж обоих игроков и досрочный старт ночи хостом.
func TestShift_CoopBriefingAndEarlyNight(t *testing.T) {
	t.Parallel()

	s := New(game.ModeCoop)
	_, err := s.JoinGuest()
	require.NoError(t, err)
	s.SetConnected(posts.PostWest, true)
	s.SetConnected(posts.PostEast, true)
	applyShiftCommand(t, s, posts.PostWest, game.SetCallsign{Callsign: "Сокол"})
	applyShiftCommand(t, s, posts.PostWest, game.SetReady{Ready: true})
	applyShiftCommand(t, s, posts.PostEast, game.SetReady{Ready: true})
	s.Tick(lobbyCountdown)

	applyShiftCommand(t, s, posts.PostWest, game.CompleteBriefing{})
	assert.Empty(t, applyShiftCommand(t, s, posts.PostWest, game.CompleteBriefing{}))
	view := s.Snapshot(posts.PostEast)
	assert.Equal(t, game.PhaseBriefing, view.Phase)
	assert.Equal(t, []posts.Post{posts.PostWest}, view.Briefed)

	assert.Empty(t, s.Tick(time.Hour))
	assert.Equal(t, view, s.Snapshot(posts.PostEast))
	briefing := applyShiftCommand(t, s, posts.PostEast, game.CompleteBriefing{})
	const terminalStarted = "Терминал ПТ-7 запущен. Связь на канале установлена."
	assert.Contains(t, briefing.Events, game.RadioEvent{From: game.RadioSystem, Text: terminalStarted})
	assert.Contains(t, briefing.Events, game.LogEvent{Night: 1, Time: "день", Text: terminalStarted, Level: game.LogLevelInfo})
	s.Tick(12*time.Second + 500*time.Millisecond)
	day := s.Snapshot(posts.PostWest)
	assert.Equal(t, game.PhaseDay, day.Phase)
	assert.InDelta(t, game.FirstDaySeconds-12.5, day.DaySecondsRemaining, 0.001)
	assert.Equal(t, 27, day.EarlyBonus)

	guest := applyShiftCommand(t, s, posts.PostEast, game.StartNight{})
	assert.Empty(t, guest.Events)
	assert.Equal(t, []game.Event{game.FlashEvent{Text: "Ночь начинает хост, «Сокол». Скажите ему голосом (V)."}}, guest.Reply)
	assert.Equal(t, day, s.Snapshot(posts.PostWest))

	require.True(t, applyShiftCommand(t, s, posts.PostWest, game.StartNight{}).SnapshotChanged)
	night := s.Snapshot(posts.PostWest)
	assert.Equal(t, game.PhaseNight, night.Phase)
	assert.Zero(t, night.DaySecondsRemaining)
	assert.Equal(t, day.Energy+27, night.Energy)
	assert.Equal(t, day.MateEnergy+27, night.MateEnergy)

	assert.Empty(t, applyShiftCommand(t, s, posts.PostWest, game.StartNight{}))
	assert.Equal(t, night, s.Snapshot(posts.PostWest))
}

// TestShift_SoloManualAndAutomaticNight проверяет ручной старт ночи и переход по таймеру в одиночной смене.
func TestShift_SoloManualAndAutomaticNight(t *testing.T) {
	t.Parallel()

	for name, automatic := range map[string]bool{"manual": false, "automatic": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := New(game.ModeSolo)
			s.SetConnected(posts.PostWest, true)
			applyShiftCommand(t, s, posts.PostWest, game.SetReady{Ready: true})
			assert.Empty(t, applyShiftCommand(t, s, posts.PostEast, game.CompleteBriefing{}))
			require.Equal(t, game.PhaseBriefing, s.Phase())
			applyShiftCommand(t, s, posts.PostWest, game.CompleteBriefing{})
			day := s.Snapshot(posts.PostWest)
			require.Equal(t, game.PhaseDay, day.Phase)

			if automatic {
				s.Tick(game.FirstDaySeconds*time.Second - time.Millisecond)
				require.Equal(t, game.PhaseDay, s.Phase())
				events := s.Tick(time.Millisecond).Events
				require.Len(t, events, 5)
				const nightStarted = "Время вышло. Бункер переведён в ночной режим."
				assert.Equal(t, game.SoundEvent{Name: game.SoundCountFinal}, events[0])
				assert.Equal(t, game.RadioEvent{From: game.RadioSystem, Text: nightStarted}, events[1])
				assert.Equal(t, game.LogEvent{Night: 1, Time: "22:00", Text: nightStarted, Level: game.LogLevelInfo}, events[2])
			} else {
				applyShiftCommand(t, s, posts.PostWest, game.StartNight{})
			}
			night := s.Snapshot(posts.PostWest)
			assert.Equal(t, game.PhaseNight, night.Phase)
			if automatic {
				// После вылета у бота меньше 40 энергии, поэтому он не укрепляет свой пост.
				assert.Equal(t, day.MateEnergy-game.ScoutCost, night.MateEnergy)
				assert.Equal(t, day.Energy, night.Energy)
			} else {
				// При немедленном отбое бот успевает укрепить пост, а бонус получает только игрок.
				assert.Equal(t, day.MateEnergy-buildings.Specs[buildings.Turret].Cost, night.MateEnergy)
				assert.Equal(t, day.Energy+day.EarlyBonus, night.Energy)
			}
		})
	}
}

// TestShift_DawnAndVictory проводит смену через все семь ночей и проверяет
// таймеры, начисление энергии обоим постам и единственную финальную сводку.
func TestShift_DawnAndVictory(t *testing.T) {
	t.Parallel()

	s := New(game.ModeSolo)
	s.SetConnected(posts.PostWest, true)
	applyShiftCommand(t, s, posts.PostWest, game.SetReady{Ready: true})
	applyShiftCommand(t, s, posts.PostWest, game.CompleteBriefing{})

	for nightNumber := 1; nightNumber <= game.Nights; nightNumber++ {
		day := s.Snapshot(posts.PostWest)
		require.Equal(t, game.PhaseDay, day.Phase)
		assert.Equal(t, nightNumber, day.Night)
		assert.Zero(t, day.NightSecondsElapsed)
		dayLength := game.DayLen
		if nightNumber == 1 {
			dayLength = game.FirstDaySeconds
		}
		assert.InDelta(t, dayLength, day.DaySecondsRemaining, 0.001)

		s.Tick(time.Duration(dayLength) * time.Second)
		night := s.Snapshot(posts.PostWest)
		require.Equal(t, game.PhaseNight, night.Phase)
		assert.Equal(t, "22:00", game.GameTime(night.NightSecondsElapsed))
		assert.Zero(t, night.DaySecondsRemaining)

		// Проверяем переходы фаз отдельно от боя.
		s.pendingSpawns = nil
		s.Tick(10 * time.Second)
		assert.Equal(t, "00:00", game.GameTime(s.Snapshot(posts.PostWest).NightSecondsElapsed))
		update := s.Tick(((game.NightSeconds-40)*time.Second - 250*time.Millisecond) / game.CalmSpeed)
		assert.True(t, update.SnapshotChanged)
		assert.False(t, update.LobbyChanged)
		assert.Empty(t, update.PostEvents)
		require.Equal(t, game.PhaseNight, s.Phase())
		assert.InDelta(t, game.NightSeconds-0.25, s.Snapshot(posts.PostWest).NightSecondsElapsed, 0.001)

		dawn := s.Tick(time.Second)
		require.True(t, dawn.SnapshotChanged)
		assert.Empty(t, dawn.Events)
		report := s.Snapshot(posts.PostWest)
		assert.Equal(t, nightNumber, report.Night)
		assert.Equal(t, "05:00", game.GameTime(report.NightSecondsElapsed))
		assert.Equal(t, night.Energy+game.DawnGain, report.Energy)
		assert.Equal(t, night.MateEnergy+game.DawnGain, report.MateEnergy)
		assert.Empty(t, s.Tick(time.Hour))
		require.Len(t, dawn.PostEvents, 1)
		require.Len(t, dawn.PostEvents[posts.PostWest], 1)
		event, ok := dawn.PostEvents[posts.PostWest][0].(game.ReportEvent)
		require.True(t, ok)

		if nightNumber == game.Nights {
			assert.Equal(t, game.PhaseEnd, report.Phase)
			assert.True(t, event.Final)
			assert.Equal(t, "КОЛОННА ВЫШЛА НА МАЯК", event.Title)
			assert.Equal(t, "[ НОВАЯ СМЕНА ]", event.Next)
			assert.Empty(t, applyShiftCommand(t, s, posts.PostWest, game.StartNextDay{}))
			assert.Empty(t, applyShiftCommand(t, s, posts.PostWest, game.SetPaused{Paused: true}))
			assert.Equal(t, report, s.Snapshot(posts.PostWest))
			break
		}
		assert.Equal(t, game.PhaseReport, report.Phase)
		assert.False(t, event.Final)
		assert.Equal(t, fmt.Sprintf("СВОДКА · НОЧЬ %d", nightNumber), event.Title)
		assert.Equal(t, fmt.Sprintf("[ ДЕНЬ %d ]", nightNumber+1), event.Next)
		assert.Len(t, event.Rows, 8)
		assert.True(t, applyShiftCommand(t, s, posts.PostWest, game.StartNextDay{}).SnapshotChanged)
	}
}

// TestShift_SoloPause проверяет, что пауза замораживает часы, а снятие
// паузы продолжает ночь с того же момента.
func TestShift_SoloPause(t *testing.T) {
	t.Parallel()

	s := New(game.ModeSolo)
	s.SetConnected(posts.PostWest, true)
	applyShiftCommand(t, s, posts.PostWest, game.SetReady{Ready: true})
	applyShiftCommand(t, s, posts.PostWest, game.CompleteBriefing{})
	assert.Empty(t, applyShiftCommand(t, s, posts.PostWest, game.SetPaused{Paused: true}))
	assert.Empty(t, applyShiftCommand(t, s, posts.PostWest, game.StartNextDay{}))
	applyShiftCommand(t, s, posts.PostWest, game.StartNight{})

	s.Tick(250 * time.Millisecond)
	assert.True(t, applyShiftCommand(t, s, posts.PostWest, game.SetPaused{Paused: true}).SnapshotChanged)
	paused := s.Snapshot(posts.PostWest)
	assert.True(t, paused.CanPause)
	assert.True(t, paused.Paused)
	assert.InDelta(t, 1, paused.NightSecondsElapsed, 0.001)
	assert.False(t, paused.NightAccelerated)
	assert.Empty(t, applyShiftCommand(t, s, posts.PostWest, game.SetPaused{Paused: true}))
	assert.Empty(t, s.Tick(time.Hour))
	assert.Equal(t, paused, s.Snapshot(posts.PostWest))

	assert.True(t, applyShiftCommand(t, s, posts.PostWest, game.SetPaused{Paused: false}).SnapshotChanged)
	assert.Empty(t, s.Tick(-time.Second))
	s.Tick(250 * time.Millisecond)
	resumed := s.Snapshot(posts.PostWest)
	assert.False(t, resumed.Paused)
	assert.InDelta(t, 2, resumed.NightSecondsElapsed, 0.001)
}

// applyShiftCommand применяет команду и прерывает тест при ошибке.
func applyShiftCommand(t *testing.T, s *Shift, from posts.Post, cmd game.Command) Update {
	t.Helper()
	update, err := s.Apply(from, cmd)
	require.NoError(t, err)
	return update
}
