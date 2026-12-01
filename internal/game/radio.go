package game

import "time"

// RadioOpts задаёт уровень и адресата реплики.
type RadioOpts struct {
	Level    LogLevel
	Receiver *Post // nil - всем
	NoLog    bool
}

// QueuedRadioMessage - реплика в эфире, ждущая своего времени.
type QueuedRadioMessage struct {
	At       time.Duration
	From     RadioFrom
	Text     string
	Level    LogLevel
	Receiver *Post // nil - всем
	NoLog    bool
}

// sayPost - реплика от имени поста (игрока).
func (shift *Shift) sayPost(post Post, text string, delay time.Duration, opts RadioOpts) {
	shift.queueRadioMessage(RadioFrom(post), text, delay, opts)
}

// queueRadioMessage ставит реплику в радио в очередь. delay = 0 - доедет на ближайшем flushRadio,
// то есть в конце текущего Apply/Tick.
func (shift *Shift) queueRadioMessage(from RadioFrom, text string, delay time.Duration, opts RadioOpts) {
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
func (shift *Shift) flushRadio() ([]Event, map[Post][]Event) {
	if len(shift.queuedRadioMessages) == 0 {
		return nil, nil
	}
	var events []Event
	var perPost map[Post][]Event
	due := shift.queuedRadioMessages[:0]
	for _, msg := range shift.queuedRadioMessages {
		if msg.At > shift.gameTime {
			due = append(due, msg)
			continue
		}
		ev := RadioEvent{From: msg.From, Text: msg.Text, Level: msg.Level}
		if msg.Receiver != nil {
			if perPost == nil {
				perPost = make(map[Post][]Event)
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
func (shift *Shift) appendRadio(update *ShiftUpdate) {
	events, perPost := shift.flushRadio()
	update.Events = append(update.Events, events...)
	if len(perPost) > 0 {
		if update.PostEvents == nil {
			update.PostEvents = make(map[Post][]Event, len(perPost))
		}
		for post, evs := range perPost {
			update.PostEvents[post] = append(update.PostEvents[post], evs...)
		}
	}
}
