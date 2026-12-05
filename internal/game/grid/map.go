package grid

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/uair10/efir_backend/internal/game/posts"
)

// SquareSize - сторона квадрата А1–Е4 в клетках.
const SquareSize = 5

// Letters - буквы квадратов А1–Е4.
//
//nolint:gochecknoglobals // подписи карты
var Letters = []rune("АБВГДЕ")

// GateID - идентификатор ворот.
type GateID string

// Идентификаторы ворот по сторонам карты.
const (
	GateNW GateID = "NW"
	GateW  GateID = "W"
	GateSW GateID = "SW"
	GateNE GateID = "NE"
	GateE  GateID = "E"
	GateSE GateID = "SE"
)

// GateSpec - описание ворот.
type GateSpec struct {
	Name string
	Post posts.ID
	From string // "с запада"
	To   string // "на запад"
	Over string // "над западом"
}

// Gates - все ворота. Только для чтения.
//
//nolint:gochecknoglobals // таблица правил смены
var Gates = map[GateID]GateSpec{
	GateNW: {Name: "СЗ", Post: posts.West, From: "с северо-запада", To: "на северо-запад", Over: "над северо-западом"},
	GateW:  {Name: "З", Post: posts.West, From: "с запада", To: "на запад", Over: "над западом"},
	GateSW: {Name: "ЮЗ", Post: posts.West, From: "с юго-запада", To: "на юго-запад", Over: "над юго-западом"},
	GateNE: {Name: "СВ", Post: posts.East, From: "с северо-востока", To: "на северо-восток", Over: "над северо-востоком"},
	GateE:  {Name: "В", Post: posts.East, From: "с востока", To: "на восток", Over: "над востоком"},
	GateSE: {Name: "ЮВ", Post: posts.East, From: "с юго-востока", To: "на юго-восток", Over: "над юго-востоком"},
}

// GateIDs - все ворота в порядке.
//
//nolint:gochecknoglobals // таблица правил смены
var GateIDs = []GateID{GateNW, GateW, GateSW, GateNE, GateE, GateSE}

// NeighboringGates - соседние ворота той же стороны: туда уходит волна, когда ворота
// закрыты баррикадой.
//
//nolint:gochecknoglobals // таблица правил смены
var NeighboringGates = map[GateID][]GateID{
	GateNW: {GateW},
	GateW:  {GateNW, GateSW},
	GateSW: {GateW},
	GateNE: {GateE},
	GateE:  {GateNE, GateSE},
	GateSE: {GateE},
}

// GatePos - середина ворот на краю карты, в клетках.
//
//nolint:gochecknoglobals,mnd // таблица правил смены
var GatePos = map[GateID]Vec2{
	GateNW: {X: 7.5, Y: 0},
	GateW:  {X: 0, Y: 10},
	GateSW: {X: 7.5, Y: 20},
	GateNE: {X: 22.5, Y: 0},
	GateE:  {X: 30, Y: 10},
	GateSE: {X: 22.5, Y: 20},
}

// GateCells - клетки края карты, из которых выходят мутанты.
//
//nolint:gochecknoglobals // таблица правил смены
var GateCells = func() map[GateID][]Cell {
	c := map[GateID][]Cell{
		GateNW: {}, GateW: {}, GateSW: {}, GateNE: {}, GateE: {}, GateSE: {},
	}
	for x := 1; x <= 13; x++ {
		c[GateNW] = append(c[GateNW], Cell{X: x, Y: 0})
		c[GateSW] = append(c[GateSW], Cell{X: x, Y: Rows - 1})
	}
	for x := 16; x <= 28; x++ {
		c[GateNE] = append(c[GateNE], Cell{X: x, Y: 0})
		c[GateSE] = append(c[GateSE], Cell{X: x, Y: Rows - 1})
	}
	for y := 3; y <= 16; y++ {
		c[GateW] = append(c[GateW], Cell{X: 0, Y: y})
		c[GateE] = append(c[GateE], Cell{X: Cols - 1, Y: y})
	}
	return c
}()

// PostOfX - половина карты, которую держит пост.
func PostOfX(x int) posts.ID {
	if x < Mid {
		return posts.West
	}
	return posts.East
}

// PostName - человекочитаемое имя поста.
//
//nolint:gochecknoglobals // таблица правил смены
var PostName = map[posts.ID]string{
	posts.West: "Запад",
	posts.East: "Восток",
}

// clamp - ограничивает v диапазоном [lo, hi].
func clamp[T int | float64](v, lo, hi T) T {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// SquareName - "Б2": квадрат по координатам клетки.
func SquareName(x, y int) string {
	col := Letters[clamp(x/SquareSize, 0, Cols/SquareSize-1)]
	return string(col) + strconv.Itoa(clamp(y/SquareSize, 0, Rows/SquareSize-1)+1)
}

// SquareOrigin - левый верхний угол квадрата в клетках.
// Нераспознанная буква или цифра заменяется первой колонкой или строкой.
func SquareOrigin(name string) Cell {
	rs := []rune(name)
	col := 0
	if len(rs) > 0 {
		for i, r := range Letters {
			if r == rs[0] {
				col = i
				break
			}
		}
	}
	row := 0
	if len(rs) > 1 {
		// name[1] - цифра '1'..'4'; преобразуем в 0..3.
		if rs[1] >= '1' && rs[1] <= '4' {
			row = int(rs[1] - '1')
		}
	}
	return Cell{X: col * SquareSize, Y: row * SquareSize}
}

// IsSquareName - name вида "А1".."Е4".
func IsSquareName(name string) bool {
	rs := []rune(name)
	const squareNameLength = 2
	if len(rs) != squareNameLength {
		return false
	}
	return slices.Contains(Letters, rs[0]) && rs[1] >= '1' && rs[1] <= '4'
}

// NearestGate - ворота, ближайшие по направлению от ядра; post ограничивает
// выбор своей стороной.
func NearestGate(x, y float64, post *posts.ID) GateID {
	a := math.Atan2(y+0.5-CoreY, x+0.5-CoreX)
	best := GateW
	bd := math.Inf(1)
	for _, g := range GateIDs {
		if post != nil && Gates[g].Post != *post {
			continue
		}
		p := GatePos[g]
		ga := math.Atan2(p.Y-CoreY, p.X-CoreX)
		d := math.Abs(math.Atan2(math.Sin(a-ga), math.Cos(a-ga)))
		if d < bd {
			bd = d
			best = g
		}
	}
	return best
}

// IsGateCell - клетка края карты, на которой стоит баррикада ворот g.
func IsGateCell(g GateID, x, y int) bool {
	for _, c := range GateCells[g] {
		if c.X == x && c.Y == y {
			return true
		}
	}
	return false
}

// GateApproach - точка на пути от ядра к воротам на расстоянии dist.
func GateApproach(g GateID, dist float64) Vec2 {
	p := GatePos[g]
	dx := p.X - CoreX
	dy := p.Y - CoreY
	d := math.Hypot(dx, dy)
	return Vec2{X: CoreX + (dx/d)*dist, Y: CoreY + (dy/d)*dist}
}

// GateNames склеивает имена ворот через " и ".
func GateNames(gates []GateID) string {
	names := make([]string, len(gates))
	for i, g := range gates {
		names[i] = Gates[g].Name
	}
	return strings.Join(names, " и ")
}
