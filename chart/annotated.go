package chart

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// Note labels point At of series Series.
type Note struct {
	At, Series int
	Text       string
}

// AnnotatedOptions tune an Annotated.
type AnnotatedOptions = LineOptions

var (
	pinBase  = s.Of(s.Width(10), s.Height(10), s.NoShrink(true))
	noteBase = s.Of(s.Padding(2, 6), s.Margin(0, 0, 10, 0))
)

// Annotated draws lines with labeled notes on points.
func Annotated[L ui.ListValue[string], S ui.ListValue[Series], N ui.ListValue[Note]](label string, labels L, series S, notes N, at *ui.Signal[int], o AnnotatedOptions) ui.Element {
	names, rows, read := list[string](labels), list[Series](series), list[Note](notes)
	pinned := ui.NewMemoFunc(func() []Note {
		all := read()
		for _, n := range all {
			if n.Text == "" || n.At < 0 || n.At >= len(names()) || n.Series < 0 || n.Series >= len(rows()) {
				panic(fmt.Sprintf("chart: Annotated %q notes need text on a known point", label))
			}
		}
		return all
	}, nil)
	pinned.Peek()
	says := func() string {
		var words []string
		for _, n := range pinned.Get() {
			words = append(words, n.Text)
		}
		return strings.Join(words, ", ")
	}
	return lines(label, names, rows, at, look{curve: mc.CurveMonotone, h: o.Height, format: o.Format, comp: "Annotated", says: says,
		over: func(st stage[lineData], _ func() int) {
			c, small := ui.Current(), kit.Rem(0.7)
			// A note that moves to another point springs there.
			spots := newGlide(func() sheet {
				d := st.data.Get()
				var out sheet
				for _, n := range pinned.Get() {
					out.rows = append(out.rows, []float64{float64(nth(d.xs, n.At)), nth(nth(d.spread.rows, n.Series), n.At)})
				}
				return out
			}, ui.Snappy)
			each(func() int { return len(pinned.Get()) }, func(k int) {
				place := func() (float32, float32) {
					v := spots.row(k, 2)
					return float32(v[0]), float32(v[1])
				}
				anchor(place, s.Center, s.Center, func() {
					ui.Box().BaseStyle(pinBase).Style(s.Radius(999), s.Background(s.Palette.Warning))
				})
				anchor(place, s.Center, s.End, func() {
					note := ui.Text(func() string { return nth(pinned.Get(), k).Text }).BaseStyle(noteBase).
						Style(s.NoWrap(true), s.FontSize(small), s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Warning),
							s.Background(func() s.Color { return c.Theme().Warning.Mix(c.Theme().Background, 0.8) }))
					kit.Arrive(note, kit.From{Y: 8, Fade: 1}, 300*time.Millisecond+time.Duration(k)*80*time.Millisecond)
				})
			})
		}})
}
