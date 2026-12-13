package shift

import (
	"strings"
	"time"
	"unicode"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// RadioOpts задаёт уровень и адресата реплики.
type RadioOpts struct {
	Level    game.LogLevel
	Receiver *posts.Post // nil - всем
	NoLog    bool
	effects  radioEffects
}

// QueuedRadioMessage - реплика в эфире, ждущая своего времени.
type QueuedRadioMessage struct {
	At       time.Duration
	From     game.RadioFrom
	Text     string
	Level    game.LogLevel
	Receiver *posts.Post // nil - всем
	NoLog    bool
	effects  radioEffects
}

// sayPost - реплика от имени поста (игрока).
func (shift *Shift) sayPost(post posts.Post, text string, delay time.Duration, opts RadioOpts) {
	switch post {
	case posts.PostWest:
		shift.queueRadioMessage(game.RadioWest, text, delay, opts)
	case posts.PostEast:
		shift.queueRadioMessage(game.RadioEast, text, delay, opts)
	}
}

// queueRadioMessage ставит реплику в радио в очередь. delay = 0 - доедет на ближайшем flushRadio,
// то есть в конце текущего Apply/Tick.
func (shift *Shift) queueRadioMessage(from game.RadioFrom, text string, delay time.Duration, opts RadioOpts) {
	shift.queuedRadioMessages = append(shift.queuedRadioMessages, QueuedRadioMessage{
		At:       shift.gameTime + delay,
		From:     from,
		Text:     text,
		Level:    opts.Level,
		Receiver: opts.Receiver,
		NoLog:    opts.NoLog,
		effects:  opts.effects,
	})
}

// flushRadio доставляет созревшие реплики и возвращает их.
// Общие реплики идут в Events, приватные (Receiver != nil) - в PostEvents.
func (shift *Shift) flushRadio() ([]game.Event, map[posts.Post][]game.Event) {
	if len(shift.queuedRadioMessages) == 0 {
		return nil, nil
	}

	var events []game.Event
	var perPost map[posts.Post][]game.Event

	// Оставляем в очереди реплики, время которых ещё не наступило.
	var pending []QueuedRadioMessage
	for _, msg := range shift.queuedRadioMessages {
		if msg.At > shift.gameTime {
			pending = append(pending, msg)
			continue
		}
		events, perPost = shift.deliverRadioMessage(msg, events, perPost)
	}
	shift.queuedRadioMessages = pending
	return events, perPost
}

// deliverRadioMessage доставляет одну созревшую реплику: искажает текст,
// строит событие для радио и (если нужно) запись в журнал.
func (shift *Shift) deliverRadioMessage(
	msg QueuedRadioMessage,
	events []game.Event,
	perPost map[posts.Post][]game.Event,
) ([]game.Event, map[posts.Post][]game.Event) {
	garbled := shift.etherNoise && (msg.From == game.RadioWest || msg.From == game.RadioEast)

	text := msg.Text
	if garbled {
		text = shift.garbleMessage(msg.Text)
	} else {
		shift.applyRadioEffects(msg)
	}

	radioEv := game.RadioEvent{From: msg.From, Text: text}
	if msg.Level != "" {
		radioEv.Level = msg.Level
	}
	if garbled {
		radioEv.Garbled = true
	}
	events, perPost = shift.appendEvent(msg.Receiver, radioEv, events, perPost)

	// Пишем реплику в журнал
	if !msg.NoLog {
		level := msg.Level
		if level == "" {
			if msg.From == game.RadioSystem {
				level = game.LogLevelInfo
			} else {
				level = game.LogLevelRadio
			}
		}
		logEv := game.LogEvent{
			Night: shift.nightNumber,
			Time:  shift.timeLabel(),
			Text:  shift.radioLogText(text, msg.From),
			Level: level,
		}
		events, perPost = shift.appendEvent(msg.Receiver, logEv, events, perPost)
	}
	return events, perPost
}

// garbleMessage искажает часть непробельных символов случайными глифами помех.
// Каждый непробельный символ с вероятностью 45% заменяется глифом из jammedGlyphs.
func (shift *Shift) garbleMessage(text string) string {
	var b strings.Builder
	jammedGlyphs := []rune("▒░#·") // символы, которыми искажается чужая речь в помехах

	b.Grow(len(text))
	for _, r := range text {
		if !unicode.IsSpace(r) && shift.random() < 0.45 {
			b.WriteRune(jammedGlyphs[shift.randomIndex(len(jammedGlyphs))])
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// appendRadio добавляет созревшие реплики к событиям той же команды или такта.
func (shift *Shift) appendRadio(update *Update) {
	pings, squares, requests := len(shift.pings), len(shift.squarePings), len(shift.energyRequests)
	events, perPost := shift.flushRadio()
	update.SnapshotChanged = update.SnapshotChanged || pings != len(shift.pings) ||
		squares != len(shift.squarePings) || requests != len(shift.energyRequests)
	update.Events = append(update.Events, events...)
	if len(perPost) > 0 {
		if update.PostEvents == nil {
			update.PostEvents = make(map[posts.Post][]game.Event, len(perPost))
		}
		for post, evs := range perPost {
			update.PostEvents[post] = append(update.PostEvents[post], evs...)
		}
	}
}

// appendEvent кладёт событие в PostEvents для конкретного человека
// или в общие Events, если receiver == nil.
// События для ботов не кладутся в PostEvents - их никто не прочитает.
func (shift *Shift) appendEvent(
	receiver *posts.Post,
	ev game.Event,
	events []game.Event,
	perPost map[posts.Post][]game.Event,
) ([]game.Event, map[posts.Post][]game.Event) {
	if receiver == nil {
		return append(events, ev), perPost
	}
	p, ok := shift.participants[*receiver]
	// Не отправляем событие боту
	if !ok || p.Bot {
		return events, perPost
	}
	if perPost == nil {
		perPost = make(map[posts.Post][]game.Event)
	}
	perPost[*receiver] = append(perPost[*receiver], ev)
	return events, perPost
}

// radioLogText добавляет к тексту подпись говорящего для журнала.
func (shift *Shift) radioLogText(text string, from game.RadioFrom) string {
	switch from {
	case game.RadioDrone:
		return "ДРОН: " + text
	case game.RadioWest:
		return strings.ToUpper(shift.participants[posts.PostWest].Callsign.String()) + ": " + text
	case game.RadioEast:
		return strings.ToUpper(shift.participants[posts.PostEast].Callsign.String()) + ": " + text
	default:
		return text
	}
}

// radioEffects передаются вместе с докладом и применяются только при разборчивой доставке.
type radioEffects struct {
	pings  []grid.Vec2
	square string
	loss   *botLoss
}

type botLoss struct {
	cell grid.Cell
	kind buildings.Type
}

func (shift *Shift) applyRadioEffects(msg QueuedRadioMessage) {
	effects := msg.effects
	if shift.bot == nil {
		return
	}
	post := shift.bot.post
	for _, point := range effects.pings {
		shift.pings = append(shift.pings, Ping{X: point.X, Y: point.Y, From: post, Until: shift.gameTime + pingsLife})
	}
	if effects.square != "" {
		const botSquarePingLife = 10 * time.Second
		shift.squarePings = append(shift.squarePings, SquarePing{Square: effects.square, From: post, Until: shift.gameTime + botSquarePingLife})
	}
	if effects.loss != nil && shift.buildingAt(effects.loss.cell.X, effects.loss.cell.Y) == nil {
		shift.openBotEnergyRequest(*effects.loss)
	}
}

// openBotEnergyRequest добавляет доставленную просьбу в снимок игрока
// и сохраняет клетку для восстановления постройки после перевода.
func (shift *Shift) openBotEnergyRequest(loss botLoss) {
	bot := shift.bot
	if bot.lossCells == nil {
		bot.lossCells = make(map[int]grid.Cell)
	}
	bot.nextRequestID++
	bot.lossCells[bot.nextRequestID] = loss.cell
	shift.energyRequests = append(shift.energyRequests, game.EnergyRequest{
		ID: bot.nextRequestID, From: bot.post, To: posts.OtherPost(bot.post),
		Type: loss.kind, Cost: buildings.Specs[loss.kind].Cost,
	})
}
