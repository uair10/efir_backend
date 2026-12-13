package shift

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

const (
	botScoutDelay        = 4 * time.Second
	botFuelDelay         = 6 * time.Second
	botBuildDelay        = 8 * time.Second
	botRebuildDelay      = 2500 * time.Millisecond
	botScoutHelpDelay    = 2500 * time.Millisecond
	botSupportBuildDelay = 3500 * time.Millisecond
	botSupportCooldown   = 40 * time.Second
	botFortifyMin        = 40
	botGateDistance      = 5
	botCoreClearance     = 2.5
	botSpotJitter        = 0.6
)

type botPartner struct {
	post posts.Post

	actions              []botAction
	dayBuilt, gateHelped bool
	helpUntil, askUntil  time.Duration
	nextScan             time.Duration
	reported             map[int]struct{}
	reportedRevuns       map[int]struct{}

	nextRequestID  int
	lossCells      map[int]grid.Cell
	reservedEnergy int // Переводы на повторную стройку не расходуются на другие поручения.
}

type botAction struct {
	at  time.Duration
	run func(*Update)
}

// scheduleBot хранит поручения в порядке исполнения, включая совпадающие сроки.
func (shift *Shift) scheduleBot(delay time.Duration, run func(*Update)) {
	bot := shift.bot
	bot.actions = append(bot.actions, botAction{at: shift.gameTime + delay, run: run})
	slices.SortStableFunc(bot.actions, func(a, b botAction) int {
		return cmp.Compare(a.at, b.at)
	})
}

// runBotActions выполняет поручения, срок которых наступил по игровым часам.
// Поручение снимается с очереди до вызова, чтобы обработчик мог назначить новое.
func (shift *Shift) runBotActions(update *Update) {
	bot := shift.bot
	for len(bot.actions) > 0 && bot.actions[0].at <= shift.gameTime {
		action := bot.actions[0]
		bot.actions[0] = botAction{}
		bot.actions = bot.actions[1:]
		action.run(update)
	}
}

// planBotDay запускается на первом и последующих днях после прогноза волны.
func (shift *Shift) planBotDay() {
	bot := shift.bot
	if bot == nil {
		return
	}
	bot.dayBuilt, bot.gateHelped = false, false
	// За ночь человек мог сам занять клетку, для которой просили энергию.
	shift.energyRequests = slices.DeleteFunc(shift.energyRequests, func(request game.EnergyRequest) bool {
		cell, ok := bot.lossCells[request.ID]
		if !ok || shift.buildingAt(cell.X, cell.Y) == nil {
			return false
		}
		delete(bot.lossCells, request.ID)
		return true
	})
	shift.scheduleBot(botScoutDelay, shift.botScout)
	shift.scheduleBot(botFuelDelay, shift.botFuelUp)
	shift.scheduleBot(botBuildDelay, shift.botDayBuild)
}

// botSay отправляет сообщение по рации от лица бота.
func (shift *Shift) botSay(text string, delay time.Duration, effects radioEffects) {
	shift.sayPost(shift.bot.post, text, delay, RadioOpts{effects: effects})
}

// botAvailableEnergy возвращает количество доступной боту энергии.
func (shift *Shift) botAvailableEnergy() int {
	return shift.energy[shift.bot.post] - shift.bot.reservedEnergy
}

// botScout выполняет разведку ворот ботом.
func (shift *Shift) botScout(update *Update) {
	bot := shift.bot
	if shift.phase != game.PhaseDay || shift.botAvailableEnergy() < game.ScoutCost {
		return
	}
	var own []grid.GateID
	for _, gate := range grid.GateIDs {
		if _, known := shift.intel[gate]; !known && grid.Gates[gate].Post == bot.post {
			own = append(own, gate)
		}
	}
	if len(own) == 0 {
		return
	}
	main := shift.nightPlan.MainGate
	target := main
	const scoutMainChance = 0.5
	if !slices.Contains(own, main) || shift.random() >= scoutMainChance {
		target = own[shift.randomIndex(len(own))]
	}
	update.merge(shift.scoutGate(bot.post, target))
}

// botDayBuild ставит постройку от лица бота.
func (shift *Shift) botDayBuild(update *Update) {
	bot := shift.bot
	if shift.phase != game.PhaseDay || bot.dayBuilt {
		return
	}
	bot.dayBuilt = true
	main := shift.nightPlan.MainGate
	known := shift.intel[main].mainAttack && !shift.intel[main].droneLost
	human := posts.OtherPost(bot.post)
	if known && grid.Gates[main].Post == human {
		shift.botHelpGate(main, update)
	}
	if shift.botAvailableEnergy() < botFortifyMin {
		return
	}
	target := main
	if !known || grid.Gates[main].Post != bot.post {
		var own []grid.GateID
		for _, gate := range grid.GateIDs {
			if grid.Gates[gate].Post == bot.post {
				own = append(own, gate)
			}
		}
		target = own[shift.randomIndex(len(own))]
	}
	const minDistance, distanceSpan = 4.5, 2
	spot, ok := shift.botBuildTurret(grid.GateApproach(target, minDistance+shift.random()*distanceSpan), &bot.post, update)
	if ok {
		shift.botSay(fmt.Sprintf("Укрепляюсь: турель в %s.", grid.SquareName(spot.X, spot.Y)), 0, radioEffects{})
	}
}

// botHelpGate ставит турель у ворот игрока, если разведка обнаружила там основной удар.
// Одной успешной установки за день достаточно.
func (shift *Shift) botHelpGate(id grid.GateID, update *Update) {
	bot := shift.bot
	if shift.phase != game.PhaseDay || bot.gateHelped {
		return
	}
	gate := grid.Gates[id]
	if shift.botAvailableEnergy() < game.HelpCost {
		shift.botSay(fmt.Sprintf("Основной на тебя, %s. Помог бы, но у меня %d ⚡. Держи сам.", gate.From, shift.botAvailableEnergy()), 0, radioEffects{})
		return
	}
	spot, ok := shift.botBuildTurret(grid.GateApproach(id, botGateDistance), &gate.Post, update)
	if !ok {
		shift.botSay(fmt.Sprintf("Хотел поставить тебе турель у ворот %s, но там темно. Поставь радар.", gate.Name), 0, radioEffects{})
		return
	}
	bot.gateHelped = true
	shift.botSay(fmt.Sprintf("Основной на тебя %s. Поставил тебе турель в %s.", gate.From, grid.SquareName(spot.X, spot.Y)), 0, radioEffects{})
}

// botBuildTurret ищет ближайшую допустимую клетку, сохраняя порядок обхода эталона.
func (shift *Shift) botBuildTurret(target grid.Vec2, region *posts.Post, update *Update) (grid.Cell, bool) {
	post := shift.bot.post
	best := grid.Cell{}
	distance := math.Inf(1)
	for y := 1; y < grid.Rows-1; y++ {
		for x := 1; x < grid.Cols-1; x++ {
			if region != nil && grid.PostOfX(x) != *region {
				continue
			}
			cell := grid.Cell{X: x, Y: y}
			center := cell.Center()
			if math.Hypot(center.X-grid.CoreX, center.Y-grid.CoreY) < botCoreClearance ||
				shift.buildRefusal(post, buildings.Turret, x, y) != "" {
				continue
			}
			score := math.Hypot(center.X-target.X, center.Y-target.Y) + shift.random()*botSpotJitter
			if score < distance {
				best, distance = cell, score
			}
		}
	}
	if math.IsInf(distance, 1) {
		return grid.Cell{}, false
	}
	update.merge(shift.placeBuilding(post, buildings.Turret, best.X, best.Y))
	return best, true
}

// botReportOwnDrone отправляет в рацию отчет о разведке бота.
func (shift *Shift) botReportOwnDrone(id grid.GateID, description string, main bool) {
	tail := "Не основной."
	effects := radioEffects{}
	if main {
		effects.square = botGateSquare(id)
		tail = fmt.Sprintf("Основной удар на меня! Помощь пригодится в %s.", effects.square)
	}
	shift.botSay(fmt.Sprintf("Слетал дроном %s: %s. %s", grid.Gates[id].To, description, tail), 0, effects)
}

// botOnScoutReport реагирует на доклад дрона игрока об основном ударе.
// Бот либо планирует турель на стороне игрока, либо отмечает, где помощь нужна ему самому.
func (shift *Shift) botOnScoutReport(id grid.GateID, main bool) {
	if !main {
		return
	}
	gate := grid.Gates[id]
	if gate.Post != shift.bot.post {
		shift.scheduleBot(botScoutHelpDelay, func(update *Update) { shift.botHelpGate(id, update) })
		return
	}
	square := botGateSquare(id)
	shift.botSay(fmt.Sprintf("Понял, основной ко мне %s. Будет лишняя энергия, помоги турелью в %s.",
		gate.From, square), botScoutReplyDelay, radioEffects{square: square})
}

// botGateSquare возвращает квадрат на подходе к воротам для подсказки, где поставить турель.
func botGateSquare(id grid.GateID) string {
	cell := grid.GateApproach(id, botGateDistance).Cell()
	return grid.SquareName(cell.X, cell.Y)
}

// botOnBarricade подтверждает установку баррикады игроком и называет ворота обхода.
func (shift *Shift) botOnBarricade(id grid.GateID) {
	gate := grid.Gates[id]
	around := grid.GateNames(grid.NeighboringGates[id])
	text := fmt.Sprintf("Понял, %s закрыто. Значит, жди их на %s.", gate.Name, around)
	if gate.Post == shift.bot.post {
		text = fmt.Sprintf("Спасибо, что закрыл мне %s. Встречу их на %s.", gate.Name, around)
	}
	shift.botSay(text, botReplyDelay, radioEffects{})
}

const (
	botReplyDelay      = 1400 * time.Millisecond
	botHelpReplyDelay  = 1200 * time.Millisecond
	botScoutReplyDelay = 1500 * time.Millisecond
	botLossReportDelay = 600 * time.Millisecond
)

// botOnPing отвечает на метку с учётом стороны карты и мутантов поблизости.
func (shift *Shift) botOnPing(x, y float64) {
	const nearby, cellCenterOffset = 2.5, 0.5
	text := "Принял, смотрю."
	if grid.PostOfX(int(x)) != shift.bot.post {
		text = "Принял, гляну в ту сторону."
	}
	for _, enemy := range shift.enemies {
		if !enemy.Dead && math.Hypot(enemy.X-x-cellCenterOffset, enemy.Y-y-cellCenterOffset) < nearby {
			text = "Вижу метку, там отметки. Подстрахую, если дотянусь."
			break
		}
	}
	shift.botSay(text, botReplyDelay, radioEffects{})
}

// botOnHelp принимает просьбу о турели при достаточной энергии и запускает отсчёт
// до следующей доступной просьбы сразу, пока стройка ещё ждёт своего срока.
func (shift *Shift) botOnHelp(square string) {
	bot := shift.bot
	if shift.gameTime < bot.helpUntil {
		shift.botSay("Только что помогал, дай пару секунд.", botHelpReplyDelay, radioEffects{})
		return
	}
	if energy := shift.botAvailableEnergy(); energy < game.HelpCost {
		shift.botSay(fmt.Sprintf("Нечем: у меня %d ⚡. Кину метки, держись.", energy), botHelpReplyDelay, radioEffects{})
		return
	}
	bot.helpUntil = shift.gameTime + botSupportCooldown
	shift.botSay(fmt.Sprintf("Иду в %s.", square), botHelpReplyDelay, radioEffects{})
	shift.scheduleBot(botSupportBuildDelay, func(update *Update) { shift.botBuildSupport(square, update) })
}

// botBuildSupport повторно проверяет энергию перед стройкой и ищет допустимую клетку
// как в запрошенном квадрате, так и рядом с ним.
func (shift *Shift) botBuildSupport(square string, update *Update) {
	if shift.phase != game.PhaseDay && shift.phase != game.PhaseNight {
		return
	}
	origin := grid.SquareOrigin(square)
	const halfSquare = float64(grid.SquareSize) / 2
	target := grid.Vec2{X: float64(origin.X) + halfSquare, Y: float64(origin.Y) + halfSquare}
	if shift.botAvailableEnergy() >= game.HelpCost {
		if spot, ok := shift.botBuildTurret(target, nil, update); ok {
			got := grid.SquareName(spot.X, spot.Y)
			text := fmt.Sprintf("Поставил турель в %s.", got)
			if got != square {
				text = fmt.Sprintf("В %s темно, поставил турель рядом, в %s.", square, got)
			}
			shift.botSay(text, 0, radioEffects{})
			return
		}
	}
	shift.botSay(fmt.Sprintf("В %s не вышло: негде поставить, темно.", square), 0, radioEffects{})
}

// botOnLost привязывает запрос к клетке только после доставки разборчивого доклада.
func (shift *Shift) botOnLost(building *buildings.Building) {
	if building.Post != shift.bot.post || (building.Type != buildings.Turret && building.Type != buildings.Radar) {
		return
	}
	spec := buildings.Specs[building.Type]
	loss := botLoss{cell: grid.Cell{X: building.X, Y: building.Y}, kind: building.Type}
	shift.botSay(fmt.Sprintf("Потерял %s в %s. Подкинь %d ⚡, поставлю заново.",
		strings.ToLower(spec.Name), grid.SquareName(building.X, building.Y), spec.Cost),
		botLossReportDelay, radioEffects{loss: &loss})
}

// botOnGift резервирует полученную энергию до попытки восстановить постройку.
// Если к этому моменту клетка занята, энергия остаётся у бота.
func (shift *Shift) botOnGift(request game.EnergyRequest, cell grid.Cell) {
	bot := shift.bot
	bot.reservedEnergy += request.Cost
	shift.botSay(fmt.Sprintf("Получил. Ставлю %s обратно.", strings.ToLower(buildings.Specs[request.Type].Name)),
		time.Second, radioEffects{})
	shift.scheduleBot(botRebuildDelay, func(update *Update) {
		bot.reservedEnergy -= request.Cost
		if shift.buildingAt(cell.X, cell.Y) != nil || shift.hasEnemyAt(cell.X, cell.Y) {
			return
		}
		// Координаты уже известны боту. Потеря радара могла оставить клетку без обзора.
		building := shift.addBuilding(bot.post, request.Type, cell.X, cell.Y)
		shift.energy[bot.post] -= request.Cost
		shift.recomputeVision()
		update.merge(shift.buildPlacedUpdate(*building))
	})
}
