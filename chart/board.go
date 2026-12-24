package chart

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// spot is a mark's tip, choice and color.
type spot struct {
	tip        string
	pick, tint int
	// round is a dot, else a bar.
	round bool
}

// board is a chart of marks laid out.
type board struct {
	axes
	// n counts the choices; names fill the legend.
	n     int
	names []string
	spots []spot
	// places has a row per mark, then the chart's own.
	places sheet
	// The rest is for a chart's own drawing.
	links [][2]int
	tags  []int
	notes []string
	spans []mc.Span
}

// put adds numbers under a key.
func (b *board) put(key string, row ...float64) {
	b.places.keys, b.places.rows = append(b.places.keys, key), append(b.places.rows, row)
}

// bar adds a bar; it grows out of root.
func (b *board) bar(key, tip string, pick, tint int, x, y mc.Span, root float32, more ...float64) {
	b.spots = append(b.spots, spot{tip: tip, pick: pick, tint: tint})
	b.put(key, append([]float64{float64(x.Lo), float64(x.Hi), float64(y.Lo), float64(y.Hi), float64(root)}, more...)...)
}

// dot adds a dot of size units of spacing.
func (b *board) dot(key, tip string, pick, tint int, x, y, size float32, more ...float64) {
	b.spots = append(b.spots, spot{tip: tip, pick: pick, tint: tint, round: true})
	b.put(key, append([]float64{float64(x), float64(y), float64(size)}, more...)...)
}

// marked is how a chart shows its board.
type marked struct {
	comp string
	h    float32
	// lines draws tick lines alone; under draws all, clipped.
	lines func(*ui.Painter, ui.Rect, axes)
	under func(p *ui.Painter, r ui.Rect, b board, now scene)
	// shape is a bar's sides at growth g, or nil.
	shape func(v []float64, g float32) (x, y mc.Span)
	// place is a dot's point at growth g, or nil.
	place func(v []float64, g float32) (x, y float32)
	// ink colors a mark; its tone when nil.
	ink func(t *ui.Theme, m spot, v []float64, g float32) s.Color
	// dim is the alpha of dots not chosen.
	dim float32
	// still keeps dots from growing.
	still, legend bool
	// tight leaves no gap above the legend.
	tight bool
	// dress adds to a bar, over to the area.
	dress func(b ui.Element, row func() []float64)
	over  func(area ui.Element, st stage[board])
}

// tall grows a bar up out of its root.
func tall(v []float64, g float32) (x, y mc.Span) {
	return mc.Span{Lo: float32(v[0]), Hi: float32(v[1])}, mc.Span{Lo: lerp(v[4], v[2], g), Hi: lerp(v[4], v[3], g)}
}

// flat grows a bar sideways out of its root.
func flat(v []float64, g float32) (x, y mc.Span) {
	return mc.Span{Lo: lerp(v[4], v[0], g), Hi: lerp(v[4], v[1], g)}, mc.Span{Lo: float32(v[2]), Hi: float32(v[3])}
}

// lerp is a to b by g.
func lerp(a, b float64, g float32) float32 { return float32(a + (b-a)*float64(g)) }

// show lays out the marks lay places; at picks one.
func (m marked) show(label string, at *ui.Signal[int], lay func() board) ui.Element {
	data := laid(m.comp, label, at, func(b board) int { return b.n }, lay)
	st := newStage(data, at, func(b board) sheet { return b.places })
	if m.shape == nil {
		m.shape = tall
	}
	if m.place == nil {
		m.place = func(v []float64, _ float32) (x, y float32) { return float32(v[0]), float32(v[1]) }
	}
	if m.ink == nil {
		m.ink = func(t *ui.Theme, sp spot, _ []float64, _ float32) s.Color { return tone(t, sp.tint) }
	}
	root := column()
	if m.tight {
		root.Style(s.Gap(0))
	}
	return root.Children(func() {
		plot(label, m.h, sides(data), func(area ui.Element) {
			switch {
			case m.under != nil:
				st.draw(area, m.under)
			case m.lines != nil:
				lined(area, m.lines, func() axes { return data.Get().axes })
			}
			eachName(func() []string { return data.Get().places.keys[:len(data.Get().spots)] }, func(_ string, i func() int) {
				m.row(root, st, i)
			})
			if m.over != nil {
				m.over(area, st)
			}
		})
		if m.legend {
			legend(func() []string { return data.Get().names })
		}
	})
}

// row makes mark i.
func (m marked) row(root ui.Element, st stage[board], i func() int) {
	c, on := ui.Current(), part{root, st.at, m.comp}
	now := func() spot { return nth(st.data.Get().spots, i()) }
	row := func() []float64 { return st.shown.row(i(), 6) }
	pick, tip := func() int { return now().pick }, func() string { return now().tip }
	ink := func(t *ui.Theme) s.Color { return m.ink(t, now(), row(), st.g.Get()) }
	if ui.Untrack(now).round {
		g := st.g
		if m.still {
			g = nil
		}
		on.dot(pick, func() float32 { return c.Theme().Space(float32(row()[2])) }, g,
			func() (float32, float32) { return m.place(row(), st.g.Get()) }, ink, m.dim, tip)
		return
	}
	b := on.mark(pick, func() (x, y mc.Span) { return m.shape(row(), st.g.Get()) }, ink, tip)
	if m.dress != nil {
		m.dress(b, row)
	}
}
