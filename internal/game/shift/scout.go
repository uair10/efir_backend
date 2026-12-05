package shift

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// droneFlightDuration задаёт полный цикл полёта до ворот и обратно.
const droneFlightDuration = 3200 * time.Millisecond

// scoutDrone хранит время полёта в единицах симуляции.
type scoutDrone struct {
	gateID   grid.GateID
	elapsed  time.Duration
	finished bool // Доклад уже обработан, в том числе при досрочном отбое.
	sentBy   posts.Post
}

// progress переводит время полёта в долю от 0 до 1 для снимка.
func (drone scoutDrone) progress() float64 {
	return min(1, float64(drone.elapsed)/float64(droneFlightDuration))
}

// gateIntel хранит результат последнего вылета к воротам. Коэффициент
// фиксируется при разведке, а оценка зависит от текущих баррикад.
type gateIntel struct {
	droneLost            bool       // Дрон был потерян у ворот
	intelligenceAccuracy float64    // Точность разведки (0.8..1.2)
	mainAttack           bool       // Являются ли ворота основным вектором атаки
	post                 posts.Post // Пост, которому нужно сообщить результаты разведки
}

// scoutGate проверяет возможность вылета и списывает его стоимость.
func (shift *Shift) scoutGate(post posts.Post, gate grid.GateID) Update {
	if shift.phase != game.PhaseDay {
		return flashReply("Дрон летает только днём: ночью его собьёт Фон.")
	}
	if _, launched := shift.drones[post]; launched {
		return flashReply("Дрон уже летал сегодня. Следующий вылет завтра.")
	}
	if shift.energy[post] < game.ScoutCost {
		return flashReply(fmt.Sprintf("Не хватает энергии на вылет: нужно %d ⚡.", game.ScoutCost))
	}
	if _, ok := grid.Gates[gate]; !ok {
		return flashReply("Неизвестные ворота.")
	}
	shift.energy[post] -= game.ScoutCost
	return shift.launchScoutDrone(post, gate)
}

// launchScoutDrone регистрирует вылет. Бот может вызвать этот метод после
// собственной проверки условий и оплаты.
func (shift *Shift) launchScoutDrone(post posts.Post, gateID grid.GateID) Update {
	shift.drones[post] = scoutDrone{gateID: gateID, sentBy: post}
	update := Update{SnapshotChanged: true}
	if !shift.participants[post].Bot {
		shift.queueRadioMessage(game.RadioSystem, fmt.Sprintf("Дрон ушёл %s.", grid.Gates[gateID].To), 0, RadioOpts{Receiver: &post})
		update.addPostEvents(post, game.SoundEvent{Name: game.SoundDrone, Mine: true})
	}
	return update
}

// tickScoutDrones продвигает полёт на dt и завершает вылеты, исчерпавшие
// время полёта. Обходить посты в фиксированном порядке: доклады расходуют случайность.
// Завершённый вылет остаётся в карте до следующего дня.
func (shift *Shift) tickScoutDrones(dt time.Duration, update *Update) {
	for _, post := range [...]posts.Post{posts.PostWest, posts.PostEast} {
		drone, launched := shift.drones[post]
		if !launched || drone.finished {
			continue
		}
		drone.elapsed += dt
		if drone.elapsed >= droneFlightDuration {
			shift.reportScoutDrone(drone, update)
			drone.finished = true
		}
		shift.drones[drone.sentBy] = drone
	}
}

// finishScoutDrones выдаёт доклады оставшихся в полёте дронов при отбое
// в том же порядке, что и дневной такт.
func (shift *Shift) finishScoutDrones(update *Update) {
	for _, post := range [...]posts.Post{posts.PostWest, posts.PostEast} {
		drone, launched := shift.drones[post]
		if !launched || drone.finished {
			continue
		}
		drone.elapsed = droneFlightDuration
		shift.reportScoutDrone(drone, update)
		drone.finished = true
		shift.drones[drone.sentBy] = drone
	}
}

// resetScouting очищает разведданные и вылеты предыдущего дня.
func (shift *Shift) resetScouting() {
	clear(shift.drones)
	clear(shift.intel)
}

// reportScoutDrone фиксирует потерю дрона или результат разведки и отправляет
// личный доклад игроку. За своего дрона докладывает бот.
func (shift *Shift) reportScoutDrone(drone scoutDrone, update *Update) {
	const (
		lossChance   = 0.5 // Шанс потери дрона
		minAccuracy  = 0.8 // Минимальная точность разведки
		accuracySpan = 0.4 // TODO Добавить комментарий
	)
	gateID := drone.gateID
	gate := grid.Gates[gateID]
	flow := shift.gateFlow(gateID)
	botOwnsDrone := shift.bot != nil && shift.bot.post == drone.sentBy

	// Дрон был утерян из-за ревуна
	if flow.hasRevun() && shift.random() < lossChance {
		shift.intel[gateID] = gateIntel{droneLost: true, post: drone.sentBy}
		if botOwnsDrone {
			shift.sayPost(drone.sentBy, fmt.Sprintf("Мой дрон пропал %s. Там что-то воет, похоже на ревуна.", gate.Over), 0, RadioOpts{})
		} else {
			shift.queueRadioMessage(game.RadioDrone,
				fmt.Sprintf("Связь с дроном потеряна %s. Сильный Фон, похоже на ревуна.", gate.Over),
				0, RadioOpts{Level: game.LogLevelAlert, Receiver: &drone.sentBy})
		}
		return
	}

	// TODO Добавить комментарии
	intelligenceAccuracy := minAccuracy + shift.random()*accuracySpan
	main := gateID == shift.nightPlan.MainGate
	shift.intel[gateID] = gateIntel{intelligenceAccuracy: intelligenceAccuracy, mainAttack: main, post: drone.sentBy}

	estimateEnemies := shift.gateEstimate(gateID)
	enemiesAround := int(math.Round(float64(flow.enemiesAround) * intelligenceAccuracy))
	description := describeGateFlow(flow, estimateEnemies, enemiesAround, uniqueEnemyNames(flow.spawns), intelligenceAccuracy)
	if botOwnsDrone {
		shift.bot.reportOwnDrone(gateID, description, main)
		return
	}

	// Отправляем отчет отправителю дрона
	first, size := utf8.DecodeRuneInString(gate.From)
	from := string(unicode.ToUpper(first)) + gate.From[size:]
	level := game.LogLevelInfo
	direction := "Не основной."
	if main {
		level = game.LogLevelAlert
		direction = "ОСНОВНОЙ УДАР."
	}
	shift.queueRadioMessage(game.RadioDrone,
		fmt.Sprintf("%s: %s. %s", from, description, direction),
		0, RadioOpts{Level: level, Receiver: &drone.sentBy})
	update.addPostEvents(drone.sentBy, game.SoundEvent{Name: game.SoundData, Mine: true})
	if shift.bot != nil {
		shift.bot.onScoutReport(gateID, main)
	}
}

// gateEstimate пересчитывает округлённую оценку по текущим баррикадам
// с коэффициентом, сохранённым при успешном вылете.
func (shift *Shift) gateEstimate(gateID grid.GateID) int {
	it, ok := shift.intel[gateID]
	if !ok || it.droneLost {
		return 0
	}
	return int(math.Round(shift.gateFlow(gateID).count * it.intelligenceAccuracy))
}

// uniqueEnemyNames собирает названия видов мутантов без повторов
// в порядке первого появления в потоке.
func uniqueEnemyNames(spawns []enemies.Spawn) string {
	seen := make(map[enemies.Type]struct{}, len(spawns))
	names := make([]string, 0, len(spawns))
	for _, enemy := range spawns {
		if _, ok := seen[enemy.Type]; ok {
			continue
		}
		seen[enemy.Type] = struct{}{}
		names = append(names, enemies.Specs[enemy.Type].PluralName)
	}
	return strings.Join(names, ", ")
}

// describeGateFlow собирает текст "что выйдет из ворот" с учётом баррикад.
// estimateEnemies - оценка числа мутантов.
// enemiesAround - сколько врагов пойдут в обход ворот.
// enemyNames - уникальные множественные имена мутантов через запятую ("" - пусто).
// intelligenceAccuracy - точность разведки (0.8..1.2).
func describeGateFlow(flow gateFlow, estimateEnemies, enemiesAround int, enemyNames string, intelligenceAccuracy float64) string {
	description := game.Marks(estimateEnemies)
	if estimateEnemies > 0 && enemyNames != "" {
		description += " (" + enemyNames + ")"
	}
	if flow.closed {
		suffix := ""
		if enemiesAround > 0 {
			suffix = fmt.Sprintf(". Ещё %s пойдут в обход через %s", game.Marks(enemiesAround), grid.GateNames(flow.to))
		}
		tushi := ""
		if estimateEnemies > 0 {
			tushi = " (туши)"
		}
		return fmt.Sprintf("ворота закрыты, у баррикады %s%s%s", game.Marks(estimateEnemies), tushi, suffix)
	}
	if flow.via >= 1 {
		description += fmt.Sprintf(", из них %s в обход с закрытых %s", game.Marks(int(math.Round(flow.via*intelligenceAccuracy))), grid.GateNames(flow.from))
	}
	return description
}
