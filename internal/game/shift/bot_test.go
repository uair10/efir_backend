package shift

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

func TestBotRebuildsAfterEnergyTransfer(t *testing.T) {
	t.Parallel()
	for _, kind := range []buildings.Type{buildings.Turret, buildings.Radar} {
		t.Run(string(kind), func(t *testing.T) {
			t.Parallel()
			s := startBuildingTestShift(t, game.ModeSolo)
			west, east := posts.PostWest, posts.PostEast
			applyShiftCommand(t, s, west, game.StartNight{})
			// Выход через четыре секунды удерживает ночные часы на обычной скорости.
			s.pendingSpawns = []enemies.Spawn{{At: 4 * time.Second, Type: enemies.Shakal, Gate: grid.GateW}}
			cell := grid.Cell{X: 26, Y: 10}
			target := s.addBuilding(east, kind, cell.X, cell.Y)
			s.damageBuilding(target, target.HP, 0, &Update{})
			assert.Empty(t, s.Snapshot(west).EnergyRequests)
			s.Tick(600 * time.Millisecond)
			before := s.Snapshot(west)
			requests := before.EnergyRequests
			require.Len(t, requests, 1)
			request := requests[0]
			assert.Equal(t, game.EnergyRequest{ID: request.ID, From: east, To: west, Type: kind, Cost: buildings.Specs[kind].Cost}, request)

			cmd := game.FulfillEnergyRequest{RequestID: request.ID}
			s.radioSilence = true
			s.Tick(time.Nanosecond)
			require.NotEmpty(t, applyShiftCommand(t, s, west, cmd).Reply)
			blocked := s.Snapshot(west)
			assert.Equal(t, requests, blocked.EnergyRequests)
			assert.Equal(t, before.Energy, blocked.Energy)
			assert.Equal(t, before.MateEnergy, blocked.MateEnergy)

			s.radioSilence = false
			s.Tick(time.Nanosecond)
			require.True(t, applyShiftCommand(t, s, west, cmd).SnapshotChanged)
			assert.Empty(t, applyShiftCommand(t, s, west, cmd))
			paid := s.Snapshot(west)
			assert.Empty(t, paid.EnergyRequests)
			assert.Equal(t, before.Energy-request.Cost, paid.Energy)
			s.Tick(botRebuildDelay - time.Nanosecond)
			assert.Nil(t, s.buildingAt(cell.X, cell.Y))
			update := s.Tick(time.Nanosecond)
			rebuilt := s.buildingAt(cell.X, cell.Y)
			require.NotNil(t, rebuilt)
			assert.Equal(t, kind, rebuilt.Type)
			assert.Equal(t, east, rebuilt.Post)
			assert.Contains(t, update.Events, game.BuildPlacedEvent{Building: *rebuilt})
			assert.Equal(t, before.MateEnergy, s.Snapshot(west).MateEnergy)
		})
	}
}

func TestBotSupportCooldown(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	west := posts.PostWest
	cmd := game.RequestSupport{Square: "В2"}
	require.True(t, applyShiftCommand(t, s, west, cmd).SnapshotChanged)
	require.True(t, applyShiftCommand(t, s, west, cmd).SnapshotChanged)
	update := s.Tick(botHelpReplyDelay)
	assert.Contains(t, update.Events, game.RadioEvent{From: game.RadioEast, Text: "Иду в В2."})
	assert.Contains(t, update.Events, game.RadioEvent{From: game.RadioEast, Text: "Только что помогал, дай пару секунд."})
	before := s.Snapshot(west)
	s.Tick(botSupportBuildDelay - botHelpReplyDelay)
	assert.Equal(t, before.MateEnergy-buildings.Specs[buildings.Turret].Cost, s.Snapshot(west).MateEnergy)
}

func TestBotRefuelsItsDiesel(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name               string
		night, stock, want int
	}{
		{name: "первая ночь", night: 1, stock: game.FuelStock, want: 1},
		{name: "шестая ночь", night: 6, stock: 5, want: 2},
		{name: "остаток для человека", night: 6, stock: 3, want: 1},
		{name: "весь остаток для человека", night: 7, stock: 1, want: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := startBuildingTestShift(t, game.ModeSolo)
			s.nightNumber = tc.night
			s.fuelStock = tc.stock
			west := posts.PostWest
			s.Tick(botFuelDelay - time.Nanosecond)
			assert.Zero(t, s.Snapshot(west).MateFuelTank)
			update := s.Tick(time.Nanosecond)
			view := s.Snapshot(west)
			assert.InDelta(t, tc.want, view.MateFuelTank, 0)
			assert.Zero(t, view.FuelTank)
			assert.Equal(t, tc.stock-tc.want, view.FuelStock)
			assert.Equal(t, 1, logsContaining(update.Events, "дизель")+logsContaining(update.Events, "Дизель"))
		})
	}
}

func TestBotScoutsItsPostAndHelpsOnEarlyNight(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	s.nightPlan = enemies.Plan{MainGate: grid.GateW}
	west, east := posts.PostWest, posts.PostEast
	s.Tick(botScoutDelay - time.Nanosecond)
	assert.Empty(t, s.Snapshot(west).Drones)
	s.Tick(time.Nanosecond)
	drones := s.Snapshot(west).Drones
	require.Len(t, drones, 1)
	assert.Equal(t, east, drones[0].By)
	assert.Equal(t, east, grid.Gates[drones[0].Gate].Post)

	applyShiftCommand(t, s, west, game.ScoutGate{Gate: grid.GateW})
	update := applyShiftCommand(t, s, west, game.StartNight{})
	assert.Equal(t, 1, logsContaining(update.Events, "Поставил тебе турель"))
	assert.Empty(t, s.Snapshot(west).Drones)
}

func TestBotGarbledLossDoesNotOpenRequest(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	west, east := posts.PostWest, posts.PostEast
	applyShiftCommand(t, s, west, game.StartNight{})
	s.pendingSpawns = nil
	s.fonUntil = s.gameTime + 2*time.Second
	s.random = func() float64 { return 0 }
	target := s.addBuilding(east, buildings.Turret, 26, 10)
	s.damageBuilding(target, target.HP, 0, &Update{})
	update := s.Tick(150 * time.Millisecond)
	assert.Empty(t, s.Snapshot(west).EnergyRequests)
	for _, event := range update.Events {
		if line, ok := event.(game.RadioEvent); ok && line.From == game.RadioEast && line.Garbled {
			return
		}
	}
	t.Fatal("не получен искажённый доклад бота")
}

func TestBotReportsNightBreachAndPressure(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	west, east := posts.PostWest, posts.PostEast
	applyShiftCommand(t, s, west, game.StartNight{})
	s.pendingSpawns = nil

	// Фиксируем живых мутантов в видимой боту клетке за линией прорыва.
	cell := grid.Cell{X: 18, Y: 9}
	center := cell.Center()
	for i := range botPressureMin {
		s.enemies = append(s.enemies, &enemies.Enemy{
			ID: i + 1, Type: enemies.Shakal, Post: east, X: center.X, Y: center.Y, HP: 10000, AtCore: true,
		})
	}
	s.Tick(botScanInterval - time.Nanosecond)
	assert.Empty(t, s.Snapshot(west).Pings)
	update := s.Tick(botLeakReportDelay + time.Nanosecond)
	assert.Equal(t, 1, logsContaining(update.Events, "Метки поставил"))
	assert.Equal(t, 1, logsContaining(update.Events, "Жарко в"))
	view := s.Snapshot(west)
	require.Len(t, view.Pings, botPressureMin)
	assert.Equal(t, east, view.Pings[0].From)
	require.Len(t, view.SquarePings, 1)
	assert.Equal(t, grid.SquareName(cell.X, cell.Y), view.SquarePings[0].Square)

	update = s.Tick(2 * time.Second)
	assert.Zero(t, logsContaining(update.Events, "Метки поставил"))
	assert.Zero(t, logsContaining(update.Events, "Жарко в"))
}

func TestBotScoutsWestWhenAssignedWest(t *testing.T) {
	t.Parallel()
	s := startBuildingTestShift(t, game.ModeSolo)
	west, east := posts.PostWest, posts.PostEast
	s.participants[west], s.participants[east] = s.participants[east], s.participants[west]
	s.bot.post = west
	s.Tick(botScoutDelay)
	drones := s.Snapshot(east).Drones
	require.Len(t, drones, 1)
	assert.Equal(t, west, drones[0].By)
	assert.Equal(t, west, grid.Gates[drones[0].Gate].Post)
}
