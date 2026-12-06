package game

import "slices"

// Callsign - позывной игрока.
type Callsign string

// Позывные по порядку списка.
const (
	CallsignFirst  Callsign = "Первый"
	CallsignSecond Callsign = "Второй"
)

// Callsigns - все допустимые позывные в порядке выдачи.
//
//nolint:gochecknoglobals // справочник только для чтения
var Callsigns = [...]Callsign{
	CallsignFirst,
	CallsignSecond,
	"Заря",
	"Гранит",
	"Сокол",
	"Факел",
	"Гроза",
	"Тайга",
}

// String возвращает текстовое значение позывного.
func (c Callsign) String() string { return string(c) }

// ParseCallsign проверяет, что s - один из допустимых позывных.
// При ok == false возвращает пустой позывной.
func ParseCallsign(s string) (Callsign, bool) {
	for _, c := range Callsigns {
		if string(c) == s {
			return c, true
		}
	}
	return "", false
}

// FirstFreeCallsign возвращает первый позывной из списка, которого нет в taken.
// ok == false - свободных не осталось.
func FirstFreeCallsign(taken ...Callsign) (Callsign, bool) {
	for _, c := range Callsigns {
		if !slices.Contains(taken, c) {
			return c, true
		}
	}
	return "", false
}
