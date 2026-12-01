package enemies

import "time"

const (
	firstHowlDelay  = time.Second
	firstHowlWindow = 2 * time.Second
	howlDelay       = 6 * time.Second
	howlWindow      = 3 * time.Second
)

// InitHowl назначает время первого воя после выхода ревуна.
func (enemy *Enemy) InitHowl(random func() float64) {
	enemy.howlRemaining = firstHowlDelay + time.Duration(random()*float64(firstHowlWindow))
}

// TickHowl продвигает таймер ревуна и сообщает, когда он воет.
func (enemy *Enemy) TickHowl(dt time.Duration, random func() float64) bool {
	enemy.howlRemaining -= dt
	if enemy.howlRemaining > 0 {
		return false
	}
	enemy.howlRemaining += howlDelay + time.Duration(random()*float64(howlWindow))
	return true
}
