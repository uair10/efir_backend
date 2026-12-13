package shift

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

const (
	botScanInterval     = time.Second
	botPressureMin      = 6
	botAskCooldown      = 25 * time.Second
	botRevunReportDelay = 300 * time.Millisecond
	botLeakReportDelay  = 400 * time.Millisecond
	botBreachDepth      = 10
	botRevunDepth       = 3
)

// startBotNight назначает первую проверку через игровую секунду и очищает память о докладах.
func (shift *Shift) startBotNight() {
	bot := shift.bot
	bot.nextScan = shift.gameTime + botScanInterval
	bot.reported = make(map[int]struct{})
	bot.reportedRevuns = make(map[int]struct{})
}

// scanBotNight раз в игровую секунду проверяет прорывы, появление ревунов и угрозу на своей половине.
func (shift *Shift) scanBotNight() {
	bot := shift.bot
	if shift.gameTime < bot.nextScan {
		return
	}
	bot.nextScan += botScanInterval

	var leaks, pressure []*enemies.Enemy
	for _, enemy := range shift.enemies {
		if enemy.Post != bot.post || !shift.botSeesEnemy(enemy) {
			continue
		}
		if _, reported := bot.reported[enemy.ID]; !reported && botPastEdge(bot.post, enemy.X, botBreachDepth) {
			bot.reported[enemy.ID] = struct{}{}
			leaks = append(leaks, enemy)
		}
		if grid.PostOfX(enemy.CurrentCell().X) == bot.post {
			pressure = append(pressure, enemy)
		}
	}

	shift.botReportLeaks(leaks)
	shift.botReportRevuns()
	shift.botReportPressure(pressure)
}

// botSeesEnemy проверяет обзор поста бота по клетке, в которой находится мутант.
func (shift *Shift) botSeesEnemy(enemy *enemies.Enemy) bool {
	cell := enemy.CurrentCell()
	return grid.InBounds(cell.X, cell.Y) && shift.visibility[shift.bot.post][grid.CellIndex(cell.X, cell.Y)] != 0
}

// botReportRevuns выбирает до одного нового ревуна на каждой стороне за проверку.
// На своей стороне достаточно захода за порог от края карты, на стороне игрока нужен обзор.
func (shift *Shift) botReportRevuns() {
	bot := shift.bot
	var own, mate *enemies.Enemy
	for _, enemy := range shift.enemies {
		_, reported := bot.reportedRevuns[enemy.ID]
		if enemy.Type != enemies.Revun || reported {
			continue
		}
		if enemy.Post == bot.post && own == nil && botPastEdge(bot.post, enemy.X, botRevunDepth) {
			own = enemy
		}
		if enemy.Post != bot.post && mate == nil && shift.botSeesEnemy(enemy) {
			mate = enemy
		}
	}
	shift.botReportRevun(own, false)
	shift.botReportRevun(mate, true)
}

// botPastEdge проверяет, прошёл ли мутант больше depth клеток от края карты со стороны поста.
func botPastEdge(post posts.Post, x float64, depth int) bool {
	if post == posts.PostEast {
		return x < float64(grid.Cols-depth)
	}
	return x > float64(depth)
}

// botReportLeaks объединяет новые прорывы в один доклад с меткой на каждом мутанте.
func (shift *Shift) botReportLeaks(leaks []*enemies.Enemy) {
	if len(leaks) == 0 {
		return
	}
	var squares, kinds []string
	pings := make([]grid.Vec2, 0, len(leaks))
	for _, enemy := range leaks {
		cell := enemy.CurrentCell()
		square := grid.SquareName(cell.X, cell.Y)
		if !slices.Contains(squares, square) {
			squares = append(squares, square)
		}
		kind := enemies.Specs[enemy.Type].PluralName
		if !slices.Contains(kinds, kind) {
			kinds = append(kinds, kind)
		}
		pings = append(pings, grid.Vec2{X: enemy.X, Y: enemy.Y})
	}
	verb := "прорвались"
	if len(leaks) == 1 {
		verb = "прорвался"
	}
	shift.botSay(fmt.Sprintf("%d %s в %s, идут к ядру: %s. Метки поставил.",
		len(leaks), verb, strings.Join(squares, ", "), strings.Join(kinds, ", ")),
		botLeakReportDelay, radioEffects{pings: pings})
}

// botReportRevun сообщает о ревуне и добавляет метку, если он на стороне игрока.
func (shift *Shift) botReportRevun(enemy *enemies.Enemy, mate bool) {
	if enemy == nil {
		return
	}
	shift.bot.reportedRevuns[enemy.ID] = struct{}{}
	cell := enemy.CurrentCell()
	square := grid.SquareName(cell.X, cell.Y)
	if mate {
		shift.botSay(fmt.Sprintf("Вижу ревуна у тебя в %s. Метка на нём.", square),
			botRevunReportDelay, radioEffects{pings: []grid.Vec2{{X: enemy.X, Y: enemy.Y}}})
		return
	}
	shift.botSay(fmt.Sprintf("Ревун у меня в %s! Радары слепнут.", square), botRevunReportDelay, radioEffects{})
}

// botReportPressure просит помощи в квадрате с наибольшим числом мутантов,
// когда на своей половине их достаточно и прошла пауза после предыдущей просьбы.
func (shift *Shift) botReportPressure(pressure []*enemies.Enemy) {
	bot := shift.bot
	if len(pressure) < botPressureMin || shift.gameTime < bot.askUntil {
		return
	}
	var squares []string
	counts := make(map[string]int)
	for _, enemy := range pressure {
		cell := enemy.CurrentCell()
		square := grid.SquareName(cell.X, cell.Y)
		if counts[square] == 0 {
			squares = append(squares, square)
		}
		counts[square]++
	}
	best := squares[0]
	for _, square := range squares[1:] {
		if counts[square] > counts[best] {
			best = square
		}
	}
	bot.askUntil = shift.gameTime + botAskCooldown
	shift.botSay(fmt.Sprintf("Жарко в %s! На радаре %d. Поставь турель рядом, если дотянешься.", best, len(pressure)),
		botRevunReportDelay, radioEffects{square: best})
}
