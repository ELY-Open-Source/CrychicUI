package chart

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// part is what every mark of a chart shares.
type part struct {
	root ui.Element
	at   *ui.Signal[int]
	comp string
}

// mark is a focusable bar that tips, springs and picks.
func (m part) mark(i func() int, shape func() (x, y mc.Span), ink func(t *ui.Theme) s.Color, tip func() string) ui.Element {
	b := ui.Box().Style(m.shade(i, ink), s.Radius(kit.Radius(0.5)), s.Dynamic(func() s.Attr { return mc.RectStyle(shape()) }))
	return m.picks(b, i, tip)
}

// shade is ink, fainter unless chosen, stronger under the pointer.
func (m part) shade(i func() int, ink func(t *ui.Theme) s.Color) s.Attr {
	c := ui.Current()
	return s.Of(recolor, s.Dynamic(func() s.Attr {
		t := c.Theme()
		k := ink(t)
		if a := m.at.Get(); a >= 0 && a != i() {
			k = k.Alpha(0.4)
		}
		return s.Of(s.Background(k), s.Hover(s.Background(k.Mix(t.Text, 0.15))))
	}))
}

// dot is a focusable point that tips, springs and picks.
func (m part) dot(i func() int, size func() float32, g *ui.Animated, place func() (x, y float32), ink func(t *ui.Theme) s.Color, dim float32, tip func() string) (dot ui.Element) {
	c := ui.Current()
	anchor(place, s.Center, s.Center, func() {
		ring := func(t *ui.Theme) s.Attr { return s.Of(s.BorderWidth(2), s.BorderColor(t.Text.Alpha(0.6))) }
		b := ui.Box().Style(recolor, s.NoShrink(true), s.Radius(999), s.Width(size), s.Height(size), s.Dynamic(func() s.Attr {
			t := c.Theme()
			k, a := ink(t), m.at.Get()
			switch {
			case a == i():
				return s.Of(s.Background(k), ring(t))
			case a >= 0:
				k = k.Alpha(dim)
			}
			return s.Of(s.Background(k), s.Hover(ring(t)))
		}))
		if g != nil {
			b.Style(ui.LivePose(ui.AnimatedPose{Scale: g}))
		}
		dot = m.picks(b, i, tip)
	})
	return dot
}

// picks names b and picks i on a click.
func (m part) picks(b ui.Element, i func() int, tip func() string) ui.Element {
	return b.Focusable().Role(ui.RoleButton).Label(tip).Tooltip(tip).OnClick(func() { pick(m.root, m.at, i(), m.comp) })
}

// fixed is a row's index that never moves.
func fixed(i int) func() int { return func() int { return i } }

// values checks a value per label.
func values(comp, label string, labels []string, vs []float64) {
	named(comp, label, labels)
	if len(vs) != len(labels) {
		panic(fmt.Sprintf("chart: %s %q needs a value per label", comp, label))
	}
	finite(comp, label, vs...)
}

// table checks series of a value per label.
func table(comp, label string, labels []string, series []Series) (vals [][]float64, names []string) {
	named(comp, label, labels)
	if len(series) == 0 {
		panic(fmt.Sprintf("chart: %s %q needs series", comp, label))
	}
	for _, sr := range series {
		if len(sr.Values) != len(labels) {
			panic(fmt.Sprintf("chart: %s %q series need a value per label", comp, label))
		}
		finite(comp, label, sr.Values...)
		vals, names = append(vals, sr.Values), append(names, sr.Name)
	}
	named(comp, label, names)
	return vals, names
}

// extent is lo to hi with zero, never empty.
func extent(vs ...float64) (float64, float64) {
	lo, hi := mc.Extent(vs...)
	lo, hi = min(lo, 0), max(hi, 0)
	if lo == hi {
		hi = lo + 1
	}
	return lo, hi
}
