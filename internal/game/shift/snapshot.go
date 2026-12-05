package shift

import (
	"slices"
	"strings"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// Snapshot возвращает снимок начавшейся смены для данного поста.
func (shift *Shift) Snapshot(viewer posts.Post) game.Snapshot {
	if !shift.Started() {
		view := game.BriefingSnapshot(viewer, shift.mode, shift.paused)
		view.Phase = shift.phase
		return view
	}
	mate := posts.OtherPost(viewer)
	_, scoutedToday := shift.drones[viewer]
	view := game.Snapshot{
		Phase:               shift.phase,
		Night:               shift.nightNumber,
		Paused:              shift.paused,
		CanPause:            shift.mode == game.ModeSolo,
		DaySecondsRemaining: shift.dayRemaining.Seconds(),
		NightSecondsElapsed: shift.nightElapsed.Seconds(),
		NightAccelerated:    shift.nightAccelerated(),
		Energy:              shift.energy[viewer],
		MateEnergy:          shift.energy[mate],
		FuelStock:           shift.fuelStock,
		FuelTank:            float64(shift.fuelTank[viewer]),
		MateFuelTank:        float64(shift.fuelTank[mate]),
		CoreHP:              shift.coreHP,
		EtherNoise:          shift.etherNoise,
		ChannelJammed:       shift.channelJammed,
		CoreJammed:          shift.coreJammed,
		Briefed:             slices.Clone(shift.briefed),
		Visibility:          shift.snapshotVisibility(viewer),
		Buildings:           shift.snapshotBuildings(),
		Enemies:             shift.snapshotEnemies(viewer),
		GateIntel:           shift.snapshotGateIntel(viewer),
		ScoutedToday:        scoutedToday,
		Drones:              shift.snapshotDrones(),
	}
	if shift.phase == game.PhaseDay {
		view.EarlyBonus = shift.earlyBonus()
	}
	shift.addSupportViews(viewer, &view)
	return view
}

// snapshotVisibility кодирует обзор поста по строкам и скрывает клетки за заглушённым каналом.
func (shift *Shift) snapshotVisibility(viewer posts.Post) string {
	var vision strings.Builder
	vision.Grow(grid.Cols * grid.Rows)
	for index := range grid.Cols * grid.Rows {
		cell := shift.visionAt(viewer, index)
		if cell == jammedMateCell {
			cell = hiddenCell
		}
		vision.WriteByte(cell)
	}
	return vision.String()
}

// snapshotBuildings копирует постройки обоих постов в порядке клеток карты.
func (shift *Shift) snapshotBuildings() []game.BuildingView {
	views := make([]game.BuildingView, 0, len(shift.buildings))
	for index := range grid.Cols * grid.Rows {
		if b := shift.buildings[index]; b != nil {
			views = append(views, game.BuildingView{
				Type: b.Type, X: b.X, Y: b.Y, Post: b.Post,
				HP: b.HP, MaxHP: b.MaxHP, Angle: b.Angle,
				Jammed: b.Jammed, Hit: b.Hit > 0, Kills: b.Kills,
			})
		}
	}
	return views
}

// snapshotGateIntel включает чужие результаты только при рабочем канале данных.
func (shift *Shift) snapshotGateIntel(viewer posts.Post) map[grid.GateID]game.GateIntel {
	views := make(map[grid.GateID]game.GateIntel)
	for _, gate := range grid.GateIDs {
		intel, ok := shift.intel[gate]
		// Чужая разведка приходит по каналу данных: при глушении видна только своя
		if !ok || intel.post != viewer && shift.channelJammed {
			continue
		}
		views[gate] = game.GateIntel{
			DroneLost:       intel.droneLost,
			EstimateEnemies: shift.gateEstimate(gate),
			MainAttack:      intel.mainAttack,
		}
	}
	return views
}

// snapshotDrones собирает летящие разведывательные дроны.
func (shift *Shift) snapshotDrones() []game.DroneView {
	views := make([]game.DroneView, 0, len(shift.drones))
	for _, post := range [...]posts.Post{posts.PostWest, posts.PostEast} {
		drone, launched := shift.drones[post]
		if !launched || drone.finished {
			continue
		}
		views = append(views, game.DroneView{
			Gate:     drone.gateID,
			By:       post,
			Progress: drone.progress(),
		})
	}
	return views
}

// snapshotEnemies включает только живых мутантов в обзоре получателя.
func (shift *Shift) snapshotEnemies(viewer posts.Post) []game.EnemyView {
	var views []game.EnemyView
	for _, enemy := range shift.enemies {
		position := enemy.CurrentCell()
		if enemy.Dead || !grid.InBounds(position.X, position.Y) {
			continue
		}
		if shift.seesCell(viewer, grid.CellIndex(position.X, position.Y)) {
			views = append(views, game.EnemyView{
				ID: enemy.ID, Type: enemy.Type, X: enemy.X, Y: enemy.Y,
				HP: enemy.HP, MaxHP: enemy.MaxHP, Dir: enemy.Dir, Hit: enemy.Hit > 0, Gate: enemy.Gate,
			})
		}
	}
	return views
}

// addSupportViews дополняет снимок укреплениями, активными метками и адресными запросами.
func (shift *Shift) addSupportViews(viewer posts.Post, view *game.Snapshot) {
	for _, gate := range grid.GateIDs {
		if b := shift.barricades[gate]; b != nil {
			view.Barricades = append(view.Barricades, game.BarricadeView{Gate: gate, Owner: b.Owner, HP: b.HP, MaxHP: b.MaxHP, Hit: b.Hit > 0})
		}
	}
	for _, ping := range shift.pings {
		if left := ping.Until - shift.gameTime; left > 0 {
			view.Pings = append(view.Pings, game.PingView{X: ping.X, Y: ping.Y, From: ping.From, Left: float64(left) / float64(pingsLife)})
		}
	}
	for _, ping := range shift.squarePings {
		if ping.Until > shift.gameTime {
			view.SquarePings = append(view.SquarePings, game.SquarePingView{Square: ping.Square, From: ping.From})
		}
	}
	for _, request := range shift.energyRequests {
		if request.To == viewer {
			view.EnergyRequests = append(view.EnergyRequests, request)
		}
	}
}
