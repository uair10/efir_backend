package channel

// Тесты channelActor напрямую: обычный синхронный код, без горутин, тикеров
// и synctest. Время двигается вызовом tick(dt) (ADR-002, ADR-003).

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	posts2 "github.com/uair10/efir_backend/internal/game/posts"

	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/shift"
	"github.com/uair10/efir_backend/internal/infrastructure/logging"
)

// testActor - channelActor с хозяином и сокетом хозяина.
type testActor struct {
	*channelActor

	hostConn *Connection
	hostSock *fakeSocket
}

// newTestActor создаёт актор для проверки событий и тактов без фоновой горутины.
func newTestActor(t *testing.T, mode game.Mode) testActor {
	t.Helper()
	actor, host, err := newChannelActor(mustCode(t, "482117"), mode, logging.Discard())
	require.NoError(t, err)
	ta := testActor{channelActor: actor, hostSock: newFakeSocket()}
	ta.hostConn = ta.mustConnect(t, host, ta.hostSock)
	drain(ta.hostSock)
	return ta
}

// mustConnect подключает тестовый сокет и прерывает тест при ошибке.
func (actor testActor) mustConnect(t *testing.T, tok Token, sock Socket) *Connection {
	t.Helper()
	conn, err := actor.connect(connectEvent{tok: tok, sock: sock, log: logging.Discard()})
	require.NoError(t, err)
	return conn
}

// readyCoop - гость сел, подключился, оба готовы.
func (actor testActor) readyCoop(t *testing.T) *Connection {
	t.Helper()
	guest, err := actor.join(logging.Discard())
	require.NoError(t, err)
	guestConn := actor.mustConnect(t, guest, newFakeSocket())
	actor.command(actor.hostConn, game.SetReady{Ready: true}, "set_ready")
	actor.command(guestConn, game.SetReady{Ready: true}, "set_ready")
	drain(actor.hostSock)
	return guestConn
}

// BR-4.4: отсчёт считается от тактов; лобби уходит только при смене числа.
func TestActor_CountdownByTicks(t *testing.T) {
	t.Parallel()

	actor := newTestActor(t, game.ModeCoop)
	actor.readyCoop(t)
	require.Equal(t, game.PhaseStarting, actor.shift.Phase())

	step := 50 * time.Millisecond
	var seen []any
	for range 3 * time.Second / step {
		actor.tick(step)
		for _, l := range lobbies(t, drain(actor.hostSock)) {
			if l.Countdown == nil {
				seen = append(seen, l.Phase)
			} else {
				seen = append(seen, *l.Countdown)
			}
		}
	}
	assert.Equal(t, []any{2, 1, game.PhaseBriefing}, seen)
}

// BR-4.5: снятие готовности в отсчёте возвращает лобби; такты больше ничего не шлют.
func TestActor_UnreadyCancelsCountdown(t *testing.T) {
	t.Parallel()

	actor := newTestActor(t, game.ModeCoop)
	guestConn := actor.readyCoop(t)
	actor.tick(time.Second)
	drain(actor.hostSock)

	actor.command(guestConn, game.SetReady{Ready: false}, "set_ready")
	assert.Equal(t, game.PhaseLobby, actor.shift.Phase())
	drain(actor.hostSock)

	actor.tick(time.Minute)
	assert.Empty(t, drain(actor.hostSock))
}

// BR-4.6: solo - shift сразу на "Готов".
func TestActor_SoloShiftOnReady(t *testing.T) {
	t.Parallel()

	actor := newTestActor(t, game.ModeSolo)
	actor.command(actor.hostConn, game.SetReady{Ready: true}, "set_ready")
	assert.Equal(t, game.PhaseBriefing, actor.shift.Phase())
}

// Shift окончательный: обрыв и возврат игрока не запускают отсчёт снова.
func TestActor_ShiftIsFinal(t *testing.T) {
	t.Parallel()

	actor := newTestActor(t, game.ModeCoop)
	actor.readyCoop(t)
	actor.tick(3 * time.Second)
	require.Equal(t, game.PhaseBriefing, actor.shift.Phase())

	actor.disconnect(actor.hostConn, false)
	actor.mustConnect(t, actor.tokens[posts2.PostWest], newFakeSocket())
	assert.Equal(t, game.PhaseBriefing, actor.shift.Phase())
}

// Команда паникует - Channel пишет error, закрывает сокет отправителя (1011),
// канал продолжает работу (раздел 5).
func TestChannel_CommandPanicClosesSender(t *testing.T) {
	t.Parallel()

	r := newTestRegistry(t)
	ch, host, guest := coopWithGuest(t, r)
	hostSock := newFakeSocket()
	mustConnect(t, ch, host, hostSock)

	// Рассылка лобби после команды гостя паникует на его сокете.
	panicky := &panicSocket{fakeSocket: newFakeSocket()}
	conn := mustConnect(t, ch, guest, panicky)
	conn.Receive(game.SetCallsign{Callsign: "Заря"}, "set_callsign")

	assert.Equal(t, CloseReasonInternal, waitClosed(t, panicky.fakeSocket))

	// Канал жив.
	_, ok := ch.PostOf(host)
	assert.True(t, ok)
}

// panicSocket паникует на Send после первого вызова (первый - лобби при подключении).
type panicSocket struct {
	*fakeSocket

	sends int
}

func (p *panicSocket) Send(m Message) {
	p.sends++
	if p.sends > 1 {
		panic("boom")
	}
	p.fakeSocket.Send(m)
}

// TestActor_FinalReports проверяет доставку финальной сводки обоим игрокам и при переподключении.
func TestActor_FinalReports(t *testing.T) {
	t.Parallel()

	actor := newTestActor(t, game.ModeCoop)
	actor.shift = shift.NewWithRandom(game.ModeCoop, func() float64 { return 0 })
	actor.shift.SetConnected(posts2.PostWest, true)
	guest := actor.readyCoop(t)
	guestSock, ok := guest.sock.(*fakeSocket)
	require.True(t, ok)
	actor.tick(3 * time.Second)
	actor.command(actor.hostConn, game.CompleteBriefing{}, "complete_briefing")
	actor.command(guest, game.CompleteBriefing{}, "complete_briefing")
	actor.command(actor.hostConn, game.StartNight{}, "start_night")
	drain(actor.hostSock)
	drain(guestSock)

	actor.command(guest, game.SetPaused{Paused: true}, "set_paused")
	assert.Empty(t, drain(actor.hostSock))
	assertFlash(t, drain(guestSock), "В смене с напарником пауза недоступна.")
	assert.False(t, actor.shift.Snapshot(posts2.PostEast).Paused)

	actor.tick(game.NightSeconds * time.Second)
	report, ok := actor.shift.Report(posts2.PostWest)
	require.True(t, ok)
	require.True(t, report.Final)
	assert.Equal(t, "МАЯК ПОГАС", report.Title)
	for _, sock := range []*fakeSocket{actor.hostSock, guestSock} {
		messages := drain(sock)
		require.GreaterOrEqual(t, len(messages), 2)
		assert.Equal(t, []game.Event{report}, messages[len(messages)-2].Payload)
		assert.False(t, messages[len(messages)-2].Droppable)
		snapshot, ok := messages[len(messages)-1].Payload.(game.Snapshot)
		require.True(t, ok)
		assert.Equal(t, game.PhaseEnd, snapshot.Phase)
		assert.Zero(t, snapshot.CoreHP)
	}

	returned := newFakeSocket()
	actor.mustConnect(t, actor.tokens[posts2.PostWest], returned)
	reconnect := drain(returned)
	require.Len(t, reconnect, 3)
	assert.Equal(t, []game.Event{report}, reconnect[2].Payload)
}

func assertFlash(t *testing.T, messages []Message, text string) {
	t.Helper()
	require.Len(t, messages, 1)
	assert.Equal(t, []game.Event{game.FlashEvent{Text: text}}, messages[0].Payload)
}
