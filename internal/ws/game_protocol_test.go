package ws

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uair10/efir_backend/internal/game/posts"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/shift"
)

func BenchmarkNightSnapshot(b *testing.B) {
	const viewer = posts.PostWest
	s := shift.NewWithRandom(game.ModeSolo, func() float64 { return 0.2 })
	s.SetConnected(viewer, true)
	for _, cmd := range []game.Command{
		game.SetReady{Ready: true},
		game.CompleteBriefing{},
		game.StartNight{},
	} {
		_, err := s.Apply(viewer, cmd)
		require.NoError(b, err)
	}

	// Готовим один ночной кадр с живыми мутантами вне замера.
	snapshot := s.Snapshot(viewer)
	for range game.NightSeconds {
		if snapshot.Phase != game.PhaseNight || len(snapshot.Enemies) > 0 {
			break
		}
		s.Tick(time.Second)
		snapshot = s.Snapshot(viewer)
	}
	require.Equal(b, game.PhaseNight, snapshot.Phase)
	require.NotEmpty(b, snapshot.Enemies)

	b.Run("assemble", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			s.Snapshot(viewer)
		}
	})
	b.Run("encode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := marshalPayload(snapshot); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestMarshalShiftSnapshot(t *testing.T) {
	t.Parallel()
	snapshot := game.BriefingSnapshot(posts.PostEast, game.ModeCoop, false)
	snapshot.Buildings = []game.BuildingView{
		{Type: buildings.Turret, X: 5, Y: 6, Post: posts.PostEast, HP: 9.5, MaxHP: 10},
	}
	snapshot.GateIntel = map[grid.GateID]game.GateIntel{
		grid.GateE: {DroneLost: true},
		grid.GateW: {},
	}
	assertGameFixture(t, "shift_snapshot.json", snapshot)

	data, err := marshalPayload(game.Snapshot{Card: &game.CardView{Vote: new(false)}})
	require.NoError(t, err)
	assert.Contains(t, string(data), `"card":{"from":"","title":"","text":"","price":null,"vote":false,"mateVote":null,"result":null,"note":null}`)
}

func TestMarshalGameEvents(t *testing.T) {
	t.Parallel()
	assertGameFixture(t, "shift_events.json", []game.Event{
		game.RadioEvent{From: game.RadioSystem, Text: "Напарник пропал из эфира"},
		game.VoiceEvent{From: posts.PostWest, Seconds: 2},
		game.LogEvent{Night: 1, Time: "22:00", Text: "Ночь", Level: "info"},
		game.SoundEvent{Name: game.SoundShot, X: new(0)},
		game.BuildPlacedEvent{Building: buildings.Building{X: 4, Y: 7}},
		game.BuildingLostEvent{Building: buildings.Building{X: 4, Y: 7}},
		game.ShotEvent{X1: 1, Y1: 2, X2: 3, Y2: 4, Post: posts.PostEast},
		game.FXEvent{FX: game.EffectBurst, X: 1, Y: 2},
		game.CoreHitEvent{},
		game.GateFlashEvent{Gate: grid.GateW},
		game.FlashEvent{Text: "Недоступно"},
		game.ReportEvent{Title: "Сводка", Rows: []game.ReportRow{{Label: "Ядро", Value: "100%"}}, Next: "[ К КАРТЕ ]"},
	})
}

func assertGameFixture(t *testing.T, name string, payload any) {
	t.Helper()
	want, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	got, err := marshalPayload(payload)
	require.NoError(t, err)
	assert.JSONEq(t, string(want), string(got))
}

func TestDecodeGameCommand(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		body string
		want game.Command
	}{
		{`{"kind":"complete_briefing"}`, game.CompleteBriefing{}},
		{`{"kind":"build","building":"turret","x":0,"y":2}`, game.Build{BuildingType: buildings.Turret, Y: 2}},
		{`{"kind":"demolish","x":1,"y":2}`, game.Demolish{X: 1, Y: 2}},
		{`{"kind":"place_barricade","gate":"E"}`, game.PlaceBarricade{Gate: grid.GateE}},
		{`{"kind":"remove_barricade","gate":"E"}`, game.RemoveBarricade{Gate: grid.GateE}},
		{`{"kind":"scout_gate","gate":"E"}`, game.ScoutGate{Gate: grid.GateE}},
		{`{"kind":"place_map_marker","x":1.5,"y":2.5}`, game.PlaceMapMarker{X: 1.5, Y: 2.5}},
		{`{"kind":"request_support","square":"Б2"}`, game.RequestSupport{Square: "Б2"}},
		{`{"kind":"fulfill_energy_request","requestId":3}`, game.FulfillEnergyRequest{RequestID: 3}},
		{`{"kind":"refuel_diesel"}`, game.RefuelDiesel{}},
		{`{"kind":"vote_on_request","yes":true}`, game.VoteOnRequest{Yes: true}},
		{`{"kind":"start_night"}`, game.StartNight{}},
		{`{"kind":"set_paused","paused":false}`, game.SetPaused{}},
		{`{"kind":"start_next_day"}`, game.StartNextDay{}},
		{`{"kind":"voice","seconds":2}`, game.Voice{Seconds: 2}},
	} {
		got, _, err := decodeGameCommandWithKind([]byte(tc.body))
		require.NoError(t, err, tc.body)
		assert.Equal(t, tc.want, got, tc.body)
	}
	for _, body := range []string{`null`, `{"kind":"briefing_done"}`, `{"kind":"set_paused","paused":"false"}`} {
		_, _, err := decodeGameCommandWithKind([]byte(body))
		assert.Error(t, err, body)
	}
}

func TestMarshalEventsRejectsUnknownEnumValues(t *testing.T) {
	t.Parallel()
	for _, event := range []game.Event{
		game.RadioEvent{From: game.RadioFrom(255)},
		game.SoundEvent{Name: game.SoundName(255)},
		game.FXEvent{FX: game.EffectKind(255)},
	} {
		_, err := marshalPayload([]game.Event{event})
		require.ErrorContains(t, err, "unknown event value")
	}
}
