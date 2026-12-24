// Package health holds health and fitness components.
package health

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	centered = s.Of(s.Align(s.Center), s.Justify(s.Center))
	filled   = s.Width(s.Fill)
	kept     = s.NoShrink(true)
	flexible = s.Of(s.Grow(1), s.MinWidth(0))
	fullLine = s.Of(filled, s.MinWidth(0), s.SingleLine(true))
	restLine = s.Of(flexible, s.SingleLine(true))
	bold     = s.FontWeight(s.Bold)

	stackBase = s.Of(s.Gap(12), s.Padding(16))
	headBase  = s.Of(across, s.Gap(12))
	wordsBase = s.Gap(2)
	dotBase   = s.Size(10)
	pillBase  = s.Of(across, s.Gap(6))
	cardLook  = s.Of(filled, s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.06)}))
	quietLook = s.Of(kept, s.Radius(999), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)))

	popping = kit.From{Scale: 0.7, Fade: 1}
)

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

// rem is a font size of n root sizes.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// always is an ink that never changes.
func always(ink s.Color) func() s.Color { return func() s.Color { return ink } }

// mixed resolves the theme's from and to, k toward to.
func mixed(t *ui.Theme, from, to s.Color, k float32) s.Color {
	return t.Resolve(from).Mix(t.Resolve(to), k)
}

// blend follows the theme's mix of two palette colors.
func blend(from, to s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color { return mixed(c.Theme(), from, to, k) }
}

// num reads v; nil is NaN, outside every range.
func num[V ui.FloatValue](v V) func() float64 {
	if kit.IsNil(v) {
		return math.NaN
	}
	switch x := any(v).(type) {
	case func() float64:
		return x
	case ui.Reader[float64]:
		return x.Get
	}
	r := reflect.ValueOf(v)
	if r.CanInt() {
		return func() float64 { return float64(r.Int()) }
	}
	return r.Float
}

// whole reads v as int, -1 if out of range.
func whole[V ui.FloatValue](v V) func() int {
	if r := reflect.ValueOf(v); r.CanInt() {
		return func() int { return int(r.Int()) }
	}
	read := num(v)
	return func() int {
		n := math.Floor(read())
		if !(math.Abs(n) <= 1<<53) {
			return -1
		}
		return int(n)
	}
}

// rows keeps a row per key; item follows its value.
func rows[T any, K comparable](read func() []T, key func(T) K, row func(k K, item func() T)) {
	byKey := ui.NewMemoFunc(func() map[K]T {
		all := map[K]T{}
		for _, it := range read() {
			all[key(it)] = it
		}
		return all
	}, nil)
	ui.For(func() []K {
		var keys []K
		for _, it := range read() {
			keys = append(keys, key(it))
		}
		return keys
	}, func(k K) K { return k }, func(k K) {
		var last T
		row(k, func() T {
			// A row on its way out keeps what it showed.
			if it, ok := byKey.Get()[k]; ok {
				last = it
			}
			return last
		})
	})
}

// places makes a row for each place below n.
func places(n func() int, row func(i int)) {
	ui.For(func() []int {
		all := make([]int, n())
		for i := range all {
			all[i] = i
		}
		return all
	}, func(i int) int { return i }, row)
}

// glyph is a Lucide icon size DIP square.
func glyph[V ui.StringValue](name V, size float32) ui.Element {
	var el ui.Element
	if read, ok := any(name).(func() string); ok {
		el = ui.Icon(func() *ui.SVG { return icon.Must(read()) })
	} else {
		el = ui.Icon(icon.Must(reflect.ValueOf(name).String()))
	}
	return el.Style(s.Size(size), kept)
}

// card is the shared arriving card surface.
func card(base ...s.Attr) ui.Element {
	root := ui.Column().BaseStyle(base...).Style(cardLook, s.Radius(kit.Radius(1.5)))
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
}

// tile is a tinted icon square, units spaces wide.
func tile[V ui.StringValue](mark V, ink func() s.Color, units float32) ui.Element {
	box := ui.Box().BaseStyle(centered, s.Size(4*units)).Style(kept, s.Radius(kit.Radius(1)), s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(0.12) }))
	return box.Children(func() { glyph(mark, 16).Style(s.Size(kit.Space(units / 2))) })
}

// drawIn goes from 0 to 1 once.
func drawIn(d, delay time.Duration) *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{}, {At: d, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{Delay: delay})
}

// within is v between 0 and 1.
func within(v float64) float64 { return max(0, min(1, v)) }

// meter is a bar filled to share in ink.
func meter[V ui.StringValue](label V, share func() float64, ink *ui.AnimatedColor) ui.Element {
	level := func() float64 { return within(share()) }
	bar := ui.Box().BaseStyle(s.Height(6)).Style(filled, s.Radius(999), s.Background(s.Palette.SurfaceHover)).
		Role(ui.RoleMeter).Label(label).Range(0, 1, level)
	grow := drawIn(600*time.Millisecond, 0)
	at := ui.AnimateTo(func() float32 { return float32(level()) }, ui.Smooth)
	ui.Effect(func() {
		grow.Get()
		at.Get()
		ink.Get()
		bar.Repaint()
	})
	return bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * grow.Peek() * at.Peek(), H: r.H}, ink.Peek(), 999)
	}))
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("health: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// grouped returns what groups an integer for the locale.
func grouped() func(n int) string {
	c := ui.Current()
	return func(n int) string {
		return i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
	}
}

// ring is a circle path starting at the top, clockwise.
func ring(cx, cy, r float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-r)
	p.CubeTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	p.CubeTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	p.CubeTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	p.CubeTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	return p.Close()
}

// dial is a ring, units spaces wide, with an arc.
func dial(units float32, share func() float64, ink func() s.Color, inside func()) ui.Element {
	level := func() float64 { return within(share()) }
	d := ui.Box().BaseStyle(centered, s.Size(4*units)).Style(kept).Role(ui.RoleMeter).Range(0, 1, level)
	grow := drawIn(700*time.Millisecond, 0)
	at := ui.AnimateTo(func() float32 { return float32(level()) }, ui.Smooth)
	col := ui.AnimateColorTo(ink, ui.Snappy)
	ui.Effect(func() {
		grow.Get()
		at.Get()
		col.Get()
		d.Repaint()
	})
	d.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		w := r.W * 0.1
		cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
		p.StrokePath(ring(cx, cy, rr), w, s.Palette.SurfaceHover)
		if arc := grow.Peek() * at.Peek(); arc > 0 {
			p.StrokePath(ring(cx, cy, rr).Trim(0, arc), w, col.Peek())
		}
	}))
	return d.Children(inside)
}

// series is a line's values, its range and a guide.
type series struct {
	values        []float64
	lo, hi, guide float64
}

// trend draws a line, units spaces high; NaN: no guide.
func trend(label string, line func() series, ink s.Color, units float32) ui.Element {
	box := ui.Box().BaseStyle(s.Height(4 * units)).Style(filled).Role(ui.RoleImage).Label(label)
	now, grow := ui.NewMemoFunc(line, nil), drawIn(800*time.Millisecond, 0)
	ui.Effect(func() {
		now.Get()
		grow.Get()
		box.Repaint()
	})
	return box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		v, k, u := now.Peek(), grow.Peek(), r.H/units
		last := len(v.values) - 1
		y := func(at float64) float32 { return r.Y + u + (r.H-2*u)*float32((v.hi-at)/(v.hi-v.lo)) }
		x := func(i int) float32 { return r.X + u + (r.W-2*u)*float32(i)/float32(last) }
		if v.guide >= v.lo && v.guide <= v.hi {
			gy := y(v.guide)
			for gx := r.X; gx < r.X+r.W; gx += 2 * u {
				p.Line(gx, gy, min(gx+u, r.X+r.W), gy, 1, s.Palette.TextMuted.Alpha(0.6))
			}
		}
		var path, area ui.Path
		path.MoveTo(x(0), y(v.values[0]))
		area.MoveTo(x(0), r.Y+r.H).LineTo(x(0), y(v.values[0]))
		for i := 1; i <= last; i++ {
			path.LineTo(x(i), y(v.values[i]))
			area.LineTo(x(i), y(v.values[i]))
		}
		area.LineTo(x(last), r.Y+r.H)
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * k, H: r.H}, 0, func() { p.FillPath(area.Close(), ink.Alpha(0.12)) })
		p.StrokePath(path.Trim(0, k), u/2, ink)
		p.FillPath(ring(x(last), y(v.values[last]), u*k), ink)
	}))
}

// countdown is whole seconds left and when they change.
func countdown(now, until time.Time) (secs int64, wake time.Duration) {
	// Unix seconds: Sub saturates past 292 years.
	secs = until.Unix() - now.Unix()
	if until.Nanosecond() > now.Nanosecond() {
		secs++
	}
	wake = time.Duration((until.Nanosecond() - now.Nanosecond() + 1e9) % 1e9)
	if wake == 0 {
		wake = time.Second
	}
	return max(0, secs), wake + time.Millisecond
}

// clock formats seconds as m:ss, or h:mm:ss past an hour.
func clock(secs int64) string {
	if secs >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", secs/3600, secs/60%60, secs%60)
	}
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}
