package chart

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

// grow rises 0 to 1 once, as marks first show.
func grow() *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
}

// sheet is rows of numbers; keys name movable rows.
type sheet struct {
	keys []string
	rows [][]float64
}

// find is the row that was k's, nil if new.
func (h sheet) find(keys []string, k int) []float64 {
	if keys != nil {
		k = slices.Index(h.keys, keys[k])
	}
	return nth(h.rows, k)
}

// column is number i of every row.
func (h sheet) column(i int) []float32 {
	out := make([]float32, len(h.rows))
	for k, row := range h.rows {
		out[k] = float32(row[i])
	}
	return out
}

// fit is rows, or h's while the spring trails.
func (h sheet) fit(rows [][]float64) [][]float64 {
	if slices.EqualFunc(h.rows, rows, func(a, b []float64) bool { return len(a) == len(b) }) {
		return rows
	}
	return h.rows
}

func (h sheet) equal(o sheet) bool {
	return slices.Equal(h.keys, o.keys) && slices.EqualFunc(h.rows, o.rows, slices.Equal[[]float64])
}

// glide springs a sheet to each new target.
type glide struct {
	t        *ui.Animated
	from, to sheet
	turn     *ui.Signal[int]
}

// newGlide follows target; new rows start in place.
func newGlide(target func() sheet, a ui.Animation) *glide {
	first := ui.Untrack(target)
	g := &glide{t: ui.NewAnimated(1, a), from: first, to: first, turn: ui.NewSignal(0)}
	ui.WatchFunc(target, func(next, _ sheet) {
		if next.equal(g.to) {
			return
		}
		now := sheet{keys: g.to.keys, rows: g.peek()}
		from := make([][]float64, len(next.rows))
		for k, row := range next.rows {
			from[k] = slices.Clone(row)
			copy(from[k], now.find(next.keys, k))
		}
		g.from, g.to = sheet{next.keys, from}, next
		g.t.Jump(0)
		g.t.Animate(1, a)
		g.turn.Set(g.turn.Peek() + 1)
	}, nil)
	return g
}

func (g *glide) mix(k int, t float64) []float64 {
	out := make([]float64, len(g.to.rows[k]))
	for i, v := range g.to.rows[k] {
		out[i] = g.from.rows[k][i] + (v-g.from.rows[k][i])*t
	}
	return out
}

func (g *glide) all(t float32) [][]float64 {
	out := make([][]float64, len(g.to.rows))
	for k := range out {
		out[k] = g.mix(k, float64(t))
	}
	return out
}

// get is every row now, followed.
func (g *glide) get() [][]float64 {
	g.turn.Get()
	return g.all(g.t.Get())
}

// peek is every row now, for Draw.
func (g *glide) peek() [][]float64 { return g.all(g.t.Peek()) }

// row is row k now, followed; n zeros once gone.
func (g *glide) row(k, n int) []float64 {
	g.turn.Get()
	t := g.t.Get()
	if k < 0 || k >= len(g.to.rows) {
		return make([]float64, n)
	}
	return g.mix(k, float64(t))
}
