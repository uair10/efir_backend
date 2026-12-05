package ws

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/uair10/efir_backend/internal/channel"
	"github.com/uair10/efir_backend/internal/game"
	"github.com/uair10/efir_backend/internal/game/buildings"
	"github.com/uair10/efir_backend/internal/game/enemies"
	"github.com/uair10/efir_backend/internal/game/grid"
	"github.com/uair10/efir_backend/internal/game/posts"
)

//nolint:tagliatelle // the WebSocket contract uses camelCase fields
type gameSnapshotJSON struct {
	Phase               game.Phase                    `json:"phase"`
	Night               int                           `json:"night"`
	Paused              bool                          `json:"paused"`
	CanPause            bool                          `json:"canPause"`
	DaySecondsRemaining float64                       `json:"daySecondsRemaining"`
	EarlyBonus          int                           `json:"earlyBonus"`
	NightSecondsElapsed float64                       `json:"nightSecondsElapsed"`
	NightAccelerated    bool                          `json:"nightAccelerated"`
	Energy              int                           `json:"energy"`
	MateEnergy          int                           `json:"mateEnergy"`
	FuelStock           int                           `json:"fuelStock"`
	FuelTank            float64                       `json:"fuelTank"`
	MateFuelTank        float64                       `json:"mateFuelTank"`
	CoreHP              float64                       `json:"coreHp"`
	Card                *cardViewJSON                 `json:"card"`
	Shaft               *shaftViewJSON                `json:"shaft"`
	OpenGate            *grid.GateID                  `json:"openGate"`
	EtherNoise          bool                          `json:"etherNoise"`
	ChannelJammed       bool                          `json:"channelJammed"`
	CoreJammed          bool                          `json:"coreJammed"`
	Briefed             []posts.Post                  `json:"briefed"`
	Visibility          string                        `json:"visibility"`
	Buildings           []buildingViewJSON            `json:"buildings"`
	Enemies             []enemyViewJSON               `json:"enemies"`
	Barricades          []barricadeViewJSON           `json:"barricades"`
	GateIntel           map[grid.GateID]gateIntelJSON `json:"gateIntel"`
	Drones              []droneViewJSON               `json:"drones"`
	Pings               []pingViewJSON                `json:"pings"`
	SquarePings         []squarePingViewJSON          `json:"squarePings"`
	EnergyRequests      []energyRequestJSON           `json:"energyRequests"`
	ScoutedToday        bool                          `json:"scoutedToday"`
}

//nolint:tagliatelle // the WebSocket contract uses camelCase fields
type buildingViewJSON struct {
	Type   buildings.Type `json:"type"`
	X      int            `json:"x"`
	Y      int            `json:"y"`
	Post   posts.Post     `json:"post"`
	HP     float64        `json:"hp"`
	MaxHP  float64        `json:"maxHp"`
	Angle  float64        `json:"angle"`
	Jammed bool           `json:"jammed"`
	Hit    bool           `json:"hit"`
	Kills  int            `json:"kills"`
}

//nolint:tagliatelle // the WebSocket contract uses camelCase fields
type enemyViewJSON struct {
	ID    int          `json:"id"`
	Type  enemies.Type `json:"type"`
	X     float64      `json:"x"`
	Y     float64      `json:"y"`
	HP    float64      `json:"hp"`
	MaxHP float64      `json:"maxHp"`
	Dir   float64      `json:"dir"`
	Hit   bool         `json:"hit"`
	Gate  grid.GateID  `json:"gate"`
}

//nolint:tagliatelle // the WebSocket contract uses camelCase fields
type barricadeViewJSON struct {
	Gate  grid.GateID `json:"gate"`
	Owner posts.Post  `json:"owner"`
	HP    float64     `json:"hp"`
	MaxHP float64     `json:"maxHp"`
	Hit   bool        `json:"hit"`
}

type gateIntelJSON struct {
	DroneLost       bool  `json:"drone_lost"`
	EstimateEnemies *int  `json:"estimate_enemies,omitempty"`
	MainAttack      *bool `json:"main_attack,omitempty"`
}

type droneViewJSON struct {
	Gate     grid.GateID `json:"gate"`
	By       posts.Post  `json:"by"`
	Progress float64     `json:"progress"`
}

type pingViewJSON struct {
	X    float64    `json:"x"`
	Y    float64    `json:"y"`
	From posts.Post `json:"from"`
	Left float64    `json:"left"`
}

type squarePingViewJSON struct {
	Square string     `json:"square"`
	From   posts.Post `json:"from"`
}

type shaftViewJSON struct {
	X        int  `json:"x"`
	Y        int  `json:"y"`
	Pending  bool `json:"pending"`
	Breached bool `json:"breached"`
}

//nolint:tagliatelle // the WebSocket contract uses camelCase fields
type cardViewJSON struct {
	From     string           `json:"from"`
	Title    string           `json:"title"`
	Text     string           `json:"text"`
	Price    *string          `json:"price"`
	Vote     *bool            `json:"vote"`
	MateVote *bool            `json:"mateVote"`
	Result   *game.VoteResult `json:"result"`
	Note     *string          `json:"note"`
}

type energyRequestJSON struct {
	ID   int            `json:"id"`
	Type buildings.Type `json:"type"`
	Cost int            `json:"cost"`
}

type reportRowJSON struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Bad   bool   `json:"bad,omitempty"`
}

// eventKind is the WebSocket discriminator for game events.
type eventKind uint8

const (
	invalidEventKind eventKind = iota
	eventRadio
	eventVoice
	eventLog
	eventSound
	eventShot
	eventFx
	eventCoreHit
	eventGateFlash
	eventFlash
	eventReport
)

// MarshalText кодирует тип события для JSON.
func (value eventKind) MarshalText() ([]byte, error) {
	names := [...]string{
		eventRadio:     "radio",
		eventVoice:     "voice",
		eventLog:       "log",
		eventSound:     "sound",
		eventShot:      "shot",
		eventFx:        "fx",
		eventCoreHit:   "core_hit",
		eventGateFlash: "gate_flash",
		eventFlash:     "flash",
		eventReport:    "report",
	}
	if value == invalidEventKind || int(value) >= len(names) {
		return nil, fmt.Errorf("%w: %d", errUnknownGameEvent, value)
	}
	return []byte(names[value]), nil
}

type radioEventJSON struct {
	Kind    eventKind      `json:"kind"`
	From    game.RadioFrom `json:"from"`
	Text    string         `json:"text"`
	Level   game.LogLevel  `json:"level,omitempty"`
	Garbled bool           `json:"garbled,omitempty"`
}

type voiceEventJSON struct {
	Kind    eventKind  `json:"kind"`
	From    posts.Post `json:"from"`
	Seconds int        `json:"seconds"`
	Garbled bool       `json:"garbled"`
}

type logEventJSON struct {
	Kind  eventKind     `json:"kind"`
	Night int           `json:"night"`
	Time  string        `json:"time"`
	Text  string        `json:"text"`
	Level game.LogLevel `json:"level"`
}

type soundEventJSON struct {
	Kind eventKind      `json:"kind"`
	Name game.SoundName `json:"name"`
	X    *int           `json:"x,omitempty"`
	Mine bool           `json:"mine,omitempty"`
}

type shotEventJSON struct {
	Kind eventKind  `json:"kind"`
	X1   float64    `json:"x1"`
	Y1   float64    `json:"y1"`
	X2   float64    `json:"x2"`
	Y2   float64    `json:"y2"`
	Post posts.Post `json:"post"`
}

type fxEventJSON struct {
	Kind eventKind       `json:"kind"`
	FX   game.EffectKind `json:"fx"`
	X    float64         `json:"x"`
	Y    float64         `json:"y"`
}

type coreHitEventJSON struct {
	Kind eventKind `json:"kind"`
}

type gateFlashEventJSON struct {
	Kind eventKind   `json:"kind"`
	Gate grid.GateID `json:"gate"`
}

type flashEventJSON struct {
	Kind eventKind `json:"kind"`
	Text string    `json:"text"`
}

type reportEventJSON struct {
	Kind  eventKind       `json:"kind"`
	Title string          `json:"title"`
	Text  string          `json:"text,omitempty"`
	Rows  []reportRowJSON `json:"rows"`
	Next  string          `json:"next"`
	Final bool            `json:"final"`
}

// marshalPayload maps typed game data to the WebSocket contract.
func marshalPayload(payload any) ([]byte, error) {
	switch value := payload.(type) {
	case game.Snapshot:
		return encodeJSON(struct {
			Type     channel.ServerMessageType `json:"type"`
			Snapshot gameSnapshotJSON          `json:"snapshot"`
		}{channel.ServerMessageGame, snapshotJSON(value)})
	case []game.Event:
		events := make([]any, 0, len(value))
		for _, event := range value {
			encoded, err := eventJSON(event)
			if err != nil {
				return nil, err
			}
			events = append(events, encoded)
		}
		return encodeJSON(struct {
			Type   channel.ServerMessageType `json:"type"`
			Events []any                     `json:"events"`
		}{channel.ServerMessageEvents, events})
	default:
		return encodeJSON(payload)
	}
}

func snapshotJSON(snapshot game.Snapshot) gameSnapshotJSON {
	intel := make(map[grid.GateID]gateIntelJSON, len(snapshot.GateIntel))
	for gate, info := range snapshot.GateIntel {
		entry := gateIntelJSON{DroneLost: info.DroneLost}
		if !info.DroneLost {
			entry.EstimateEnemies = new(info.EstimateEnemies)
			entry.MainAttack = new(info.MainAttack)
		}
		intel[gate] = entry
	}
	return gameSnapshotJSON{
		Phase:               snapshot.Phase,
		Night:               snapshot.Night,
		Paused:              snapshot.Paused,
		CanPause:            snapshot.CanPause,
		DaySecondsRemaining: snapshot.DaySecondsRemaining,
		EarlyBonus:          snapshot.EarlyBonus,
		NightSecondsElapsed: snapshot.NightSecondsElapsed,
		NightAccelerated:    snapshot.NightAccelerated,
		Energy:              snapshot.Energy,
		MateEnergy:          snapshot.MateEnergy,
		FuelStock:           snapshot.FuelStock,
		FuelTank:            snapshot.FuelTank,
		MateFuelTank:        snapshot.MateFuelTank,
		CoreHP:              snapshot.CoreHP,
		Card:                (*cardViewJSON)(snapshot.Card),
		Shaft:               (*shaftViewJSON)(snapshot.Shaft),
		OpenGate:            snapshot.OpenGate,
		EtherNoise:          snapshot.EtherNoise,
		ChannelJammed:       snapshot.ChannelJammed,
		CoreJammed:          snapshot.CoreJammed,
		Briefed:             append([]posts.Post{}, snapshot.Briefed...),
		Visibility:          snapshot.Visibility,
		Buildings:           mapSlice(snapshot.Buildings, func(value game.BuildingView) buildingViewJSON { return buildingViewJSON(value) }),
		Enemies:             mapSlice(snapshot.Enemies, func(value game.EnemyView) enemyViewJSON { return enemyViewJSON(value) }),
		Barricades:          mapSlice(snapshot.Barricades, func(value game.BarricadeView) barricadeViewJSON { return barricadeViewJSON(value) }),
		GateIntel:           intel,
		Drones:              mapSlice(snapshot.Drones, func(value game.DroneView) droneViewJSON { return droneViewJSON(value) }),
		Pings:               mapSlice(snapshot.Pings, func(value game.PingView) pingViewJSON { return pingViewJSON(value) }),
		SquarePings:         mapSlice(snapshot.SquarePings, func(value game.SquarePingView) squarePingViewJSON { return squarePingViewJSON(value) }),
		EnergyRequests:      mapSlice(snapshot.EnergyRequests, encodeEnergyRequest),
		ScoutedToday:        snapshot.ScoutedToday,
	}
}

// encodeEnergyRequest передаёт поля интерфейса после того, как снимок отфильтровал запросы по адресату.
func encodeEnergyRequest(request game.EnergyRequest) energyRequestJSON {
	return energyRequestJSON{ID: request.ID, Type: request.Type, Cost: request.Cost}
}

// mapSlice preserves the contract's empty arrays even when the domain slice is nil.
func mapSlice[T, U any](values []T, convert func(T) U) []U {
	result := make([]U, len(values))
	for i, value := range values {
		result[i] = convert(value)
	}
	return result
}

func eventJSON(event game.Event) (any, error) {
	switch value := event.(type) {
	case game.BuildPlacedEvent:
		// Карта обновляется снимком, а событие запускает звук стройки.
		return soundEventJSON{Kind: eventSound, Name: game.SoundBuild, X: &value.Building.X}, nil
	case game.BuildingLostEvent:
		center := value.Building.Center()
		return fxEventJSON{Kind: eventFx, FX: game.EffectBoom, X: center.X, Y: center.Y}, nil
	case game.RadioEvent:
		return radioEventJSON{Kind: eventRadio, From: value.From, Text: value.Text, Level: value.Level, Garbled: value.Garbled}, nil
	case game.VoiceEvent:
		return voiceEventJSON{Kind: eventVoice, From: value.From, Seconds: value.Seconds, Garbled: value.Garbled}, nil
	case game.LogEvent:
		return logEventJSON{Kind: eventLog, Night: value.Night, Time: value.Time, Text: value.Text, Level: value.Level}, nil
	case game.SoundEvent:
		return soundEventJSON{Kind: eventSound, Name: value.Name, X: value.X, Mine: value.Mine}, nil
	case game.ShotEvent:
		return shotEventJSON{Kind: eventShot, X1: value.X1, Y1: value.Y1, X2: value.X2, Y2: value.Y2, Post: value.Post}, nil
	case game.FXEvent:
		return fxEventJSON{Kind: eventFx, FX: value.FX, X: value.X, Y: value.Y}, nil
	case game.CoreHitEvent:
		return coreHitEventJSON{Kind: eventCoreHit}, nil
	case game.GateFlashEvent:
		return gateFlashEventJSON{Kind: eventGateFlash, Gate: value.Gate}, nil
	case game.FlashEvent:
		return flashEventJSON{Kind: eventFlash, Text: value.Text}, nil
	case game.ReportEvent:
		return reportEventJSON{Kind: eventReport, Title: value.Title, Text: value.Text, Rows: mapSlice(value.Rows, func(row game.ReportRow) reportRowJSON { return reportRowJSON(row) }), Next: value.Next, Final: value.Final}, nil
	}
	return nil, fmt.Errorf("%w: %T", errUnknownGameEvent, event)
}

var errUnknownGameEvent = errors.New("unknown game event")

func encodeJSON(payload any) ([]byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode %T: %w", payload, err)
	}
	return data, nil
}
