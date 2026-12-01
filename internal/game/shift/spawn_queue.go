package shift

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
)

const spawnRetryDelay = 250 * time.Millisecond

// spawnDueEnemies обрабатывает выходы на текущей отметке игрового времени.
func (shift *Shift) spawnDueEnemies(update *Update) {
	for len(shift.pendingSpawns) > 0 && shift.pendingSpawns[0].At <= shift.nightElapsed {
		spawn := shift.pendingSpawns[0]
		shift.pendingSpawns = shift.pendingSpawns[1:]
		if shift.firstNightMessage(fmt.Sprintf("p%dn%d", spawn.Wave, shift.nightNumber)) {
			shift.queueRadioMessage(game.RadioSystem, fmt.Sprintf("%s. Волна %d из %d: отметки у ворот.",
				shift.timeLabel(), spawn.Wave+1, shift.nightPlan.Waves), 0, RadioOpts{Level: game.LogLevelAlert})
			update.Events = append(update.Events, game.SoundEvent{Name: game.SoundSiren})
		}
		if !shift.spawnEnemy(spawn, update) {
			shift.deferSpawn(spawn)
		}
	}
}

// deferSpawn даёт мутантам на краю время освободить клетки ворот.
func (shift *Shift) deferSpawn(spawn enemies.Spawn) {
	spawn.At = shift.nightElapsed + spawnRetryDelay
	if spawn.At >= nightDuration {
		return
	}
	index := slices.IndexFunc(shift.pendingSpawns, func(other enemies.Spawn) bool { return other.At > spawn.At })
	if index < 0 {
		index = len(shift.pendingSpawns)
	}
	shift.pendingSpawns = slices.Insert(shift.pendingSpawns, index, spawn)
}

// spawnEnemy возвращает false, если выход нужно повторить после освобождения клетки.
func (shift *Shift) spawnEnemy(spawn enemies.Spawn, update *Update) bool {
	gate := shift.spawnGate(spawn, update)
	if gate == "" {
		return false
	}
	var breachGate grid.GateID
	if spawn.Type == enemies.Tusha && shift.barricades[gate] != nil {
		breachGate = gate
	}
	cells := enemies.SpawnCells(gate, breachGate != "", func(cell grid.Cell) bool {
		return shift.buildingAt(cell.X, cell.Y) != nil || shift.hasEnemyAt(cell.X, cell.Y)
	})
	if len(cells) == 0 {
		return false
	}
	cell := cells[shift.randomIndex(len(cells))]
	center := cell.Center()
	spec := enemies.Specs[spawn.Type]
	shift.nextEnemyID++
	enemy := &enemies.Enemy{
		ID: shift.nextEnemyID, Type: spawn.Type, Gate: gate, Post: grid.Gates[gate].Post,
		X: center.X, Y: center.Y, HP: spec.HP, MaxHP: spec.HP, BreachGate: breachGate,
	}
	if enemy.Type == enemies.Revun {
		enemy.InitHowl(shift.random)
	}
	shift.enemies = append(shift.enemies, enemy)
	shift.stats.Gates[gate]++
	update.Events = append(update.Events, game.GateFlashEvent{Gate: gate})
	shift.announceEnemySpawn(enemy, update)
	return true
}

// spawnGate направляет обычных мутантов к открытым соседям закрытых ворот.
func (shift *Shift) spawnGate(spawn enemies.Spawn, update *Update) grid.GateID {
	gate := spawn.Gate
	open := enemies.SpawnGates(spawn, func(candidate grid.GateID) bool { return shift.barricades[candidate] != nil })
	if len(open) == 0 {
		return ""
	}
	if open[0] == gate {
		return gate
	}
	if shift.firstNightMessage(fmt.Sprintf("bypass%s%d", gate, shift.nightNumber)) {
		names := make([]string, 0, len(open))
		for _, candidate := range open {
			names = append(names, grid.Gates[candidate].Name)
		}
		shift.nightLog(update, fmt.Sprintf("Ворота %s закрыты: мутанты пошли в обход, через %s.",
			grid.Gates[gate].Name, strings.Join(names, " и ")), game.LogLevelInfo)
	}
	return open[shift.randomIndex(len(open))]
}

// announceEnemySpawn использует отдельные ключи для ворот и ночи.
func (shift *Shift) announceEnemySpawn(enemy *enemies.Enemy, update *Update) {
	gate := grid.Gates[enemy.Gate]
	cell := enemy.CurrentCell()
	switch enemy.Type {
	case enemies.Shakal:
		update.Events = append(update.Events, game.SoundEvent{Name: game.SoundShakal, X: &cell.X})
	case enemies.Tusha:
		update.Events = append(update.Events, game.SoundEvent{Name: game.SoundTusha, X: &cell.X})
	case enemies.Naryv:
		update.Events = append(update.Events, game.SoundEvent{Name: game.SoundBubble, X: &cell.X})
	case enemies.Revun:
		if shift.firstNightMessage(fmt.Sprintf("revun%d", shift.nightNumber)) {
			shift.nightLog(update, fmt.Sprintf("Ревун вышел из ворот %s, квадрат %s.", gate.Name, grid.SquareName(cell.X, cell.Y)), game.LogLevelAlert)
		}
	}
	if shift.firstNightMessage(fmt.Sprintf("g%s%d", enemy.Gate, shift.nightNumber)) {
		shift.nightLog(update, fmt.Sprintf("Ворота %s: первые отметки.", gate.Name), game.LogLevelMinor)
	}
	if enemy.BreachGate != "" && shift.firstNightMessage(fmt.Sprintf("ram%s%d", enemy.Gate, shift.nightNumber)) {
		shift.nightLog(update, fmt.Sprintf("Туша ломится в баррикаду на воротах %s.", gate.Name), game.LogLevelAlert)
		shift.queueRadioMessage(game.RadioSystem, fmt.Sprintf("Туша ломится в баррикаду %s.", gate.Name), 0, RadioOpts{Receiver: &gate.Post, NoLog: true})
	}
}
