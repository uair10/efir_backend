package shift

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

func TestRadioDeliversDelayedPrivateReplyWithNoise(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	east := s.participants[posts.PostEast]
	east.Callsign = "Сокол"
	s.participants[posts.PostEast] = east

	west := posts.PostWest
	s.sayPost(posts.PostEast, "А Б", time.Second, RadioOpts{Receiver: &west})
	assert.Empty(t, s.Tick(time.Second-time.Nanosecond).PostEvents)
	require.False(t, s.Snapshot(west).EtherNoise)

	// Фон появляется после постановки реплики в очередь, но до доставки.
	s.fonUntil = s.gameTime + time.Second
	samples := []float64{0.44, 0.75, 0.45}
	s.random = func() float64 {
		require.NotEmpty(t, samples)
		value := samples[0]
		samples = samples[1:]
		return value
	}
	s.queueRadioMessage(game.RadioSystem, "Контроль связи.", 0, RadioOpts{NoLog: true})
	update := s.Tick(time.Nanosecond)
	assert.Empty(t, samples)
	assert.Equal(t, []game.Event{
		game.RadioEvent{From: game.RadioEast, Text: "· Б", Garbled: true},
		game.LogEvent{Night: 1, Time: "день", Text: "СОКОЛ: · Б", Level: game.LogLevelRadio},
	}, update.PostEvents[west])
	assert.Empty(t, update.PostEvents[posts.PostEast])
	assert.Contains(t, update.Events, game.RadioEvent{From: game.RadioSystem, Text: "Контроль связи."})
	assert.Zero(t, logsContaining(update.Events, "Контроль связи."))
	assert.Zero(t, logsContaining(update.Events, "СОКОЛ:"))
	assert.Empty(t, s.Tick(time.Nanosecond).PostEvents)
}

func TestRadioDataCommandsRejectJammedChannel(t *testing.T) {
	t.Parallel()
	for _, reason := range []string{"заглушен", "выключен на замеры"} {
		t.Run(reason, func(t *testing.T) {
			t.Parallel()
			s := startBuildingTestShift(t, game.ModeCoop)
			if reason == "заглушен" {
				s.fonUntil = s.gameTime + time.Second
			} else {
				s.radioSilence = true
			}
			s.Tick(time.Nanosecond)
			west := s.Snapshot(posts.PostWest)
			east := s.Snapshot(posts.PostEast)
			require.True(t, west.ChannelJammed)
			assert.Equal(t, reason == "заглушен", west.EtherNoise)

			for _, tc := range []struct {
				cmd     game.Command
				subject string
			}{
				{game.PlaceMapMarker{X: 12, Y: 9}, "метку"},
				{game.RequestSupport{Square: "А1"}, "просьбу о помощи"},
			} {
				update := applyShiftCommand(t, s, posts.PostWest, tc.cmd)
				assert.Equal(t, flashReply("Канал данных "+reason+": "+tc.subject+" не передать. Скажите голосом (V)."), update)
				assert.Equal(t, west, s.Snapshot(posts.PostWest))
				assert.Equal(t, east, s.Snapshot(posts.PostEast))
			}
		})
	}
}

func TestRadioMapMarkerUsesCellCenterAndSenderCallsign(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeCoop)
	west := posts.PostWest
	update := applyShiftCommand(t, s, west, game.PlaceMapMarker{X: 12, Y: 9})
	require.True(t, update.SnapshotChanged)
	assert.Equal(t, []game.Event{
		game.RadioEvent{From: game.RadioWest, Text: "Метка: " + grid.SquareName(12, 9) + "."},
		game.LogEvent{Night: 1, Time: "день", Text: "ПЕРВЫЙ: Метка: " + grid.SquareName(12, 9) + ".", Level: game.LogLevelRadio},
	}, update.Events)
	for _, viewer := range []posts.Post{west, posts.PostEast} {
		assert.Equal(t, []game.PingView{{X: 12.5, Y: 9.5, From: west, Left: 1}}, s.Snapshot(viewer).Pings)
	}
}
