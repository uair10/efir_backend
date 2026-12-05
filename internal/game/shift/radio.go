package shift

import (
	"time"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// RadioOpts задаёт уровень и адресата реплики.
type RadioOpts struct {
	Level    game.LogLevel
	Receiver *posts.Post // nil - всем
	NoLog    bool
}

// QueuedRadioMessage - реплика в эфире, ждущая своего времени.
type QueuedRadioMessage struct {
	At       time.Duration
	From     game.RadioFrom
	Text     string
	Level    game.LogLevel
	Receiver *posts.Post // nil - всем
	NoLog    bool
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
	due := shift.queuedRadioMessages[:0]
	for _, msg := range shift.queuedRadioMessages {
		if msg.At > shift.gameTime {
			due = append(due, msg)
			continue
		}
		ev := game.RadioEvent{From: msg.From, Text: msg.Text, Level: msg.Level}
		if msg.Receiver != nil {
			if perPost == nil {
				perPost = make(map[posts.Post][]game.Event)
			}
			perPost[*msg.Receiver] = append(perPost[*msg.Receiver], ev)
		} else {
			events = append(events, ev)
		}
	}
	shift.queuedRadioMessages = due
	return events, perPost
}

// appendRadio добавляет созревшие реплики к событиям той же команды или такта.
func (shift *Shift) appendRadio(update *Update) {
	events, perPost := shift.flushRadio()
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
