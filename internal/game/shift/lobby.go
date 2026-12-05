package shift

import (
	"fmt"
	"time"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/posts"
)

// setCallsign разрешает выбрать свободный позывной до подтверждения готовности и запуска смены.
func (shift *Shift) setCallsign(from posts.Post, p Participant, callsign game.Callsign) (Update, error) {
	if shift.Started() {
		return Update{}, ErrWrongPhase
	}
	if _, ok := game.ParseCallsign(callsign.String()); !ok {
		return Update{}, fmt.Errorf("%w: %q", ErrInvalidCallsign, callsign)
	}
	if p.Ready {
		return Update{}, ErrCallsignLocked
	}
	if shift.participants[posts.OtherPost(from)].Callsign == callsign {
		return Update{}, ErrCallsignTaken
	}
	p.Callsign = callsign
	shift.participants[from] = p
	return Update{LobbyChanged: true}, nil
}

// setReady меняет готовность игрока и пересчитывает условия запуска смены.
func (shift *Shift) setReady(from posts.Post, p Participant, ready bool) (Update, error) {
	if shift.Started() {
		return Update{}, ErrWrongPhase
	}
	if _, ok := shift.participants[posts.OtherPost(from)]; ready && !ok {
		return Update{}, ErrPartnerMissing
	}
	p.Ready = ready
	shift.participants[from] = p
	shift.reconcileLobby()
	return Update{LobbyChanged: true, SnapshotChanged: shift.Started()}, nil
}

// reconcileLobby запускает отсчёт при готовности обоих постов и сбрасывает
// его, если кто-то снял готовность или потерял связь. Бот всегда готов и на связи.
func (shift *Shift) reconcileLobby() {
	if shift.Started() {
		return
	}
	west, east := shift.participants[posts.PostWest], shift.participants[posts.PostEast]
	if !west.Ready || !east.Ready || !west.Connected || !east.Connected {
		shift.phase = game.PhaseLobby
		shift.countdown = 0
		return
	}
	if shift.mode == game.ModeSolo {
		shift.beginBriefing()
	} else if shift.phase == game.PhaseLobby {
		shift.phase = game.PhaseStarting
		shift.countdown = lobbyCountdown
	}
}

// beginBriefing завершает отсчёт и задаёт начальную энергию постов и запас времени на первый день.
func (shift *Shift) beginBriefing() {
	shift.countdown = 0
	shift.phase = game.PhaseBriefing
	shift.nightNumber = 1
	shift.dayRemaining = game.FirstDaySeconds * time.Second
	shift.energy = map[posts.Post]int{posts.PostWest: game.StartEnergy[posts.PostWest], posts.PostEast: game.StartEnergy[posts.PostEast]}
	shift.initBuildings()
	shift.recomputeVision()
}
