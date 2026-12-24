// Package display holds small components that show data.
package display

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"
	"unicode"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// recolor eases an element's own colors to new ones.
var recolor = ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true})

// named joins a component and its caller's label.
func named(component, label string) string { return fmt.Sprintf("%s %q", component, label) }

// need panics for a nil func, signal or memo.
func need(v any, who, what string) {
	if kit.IsNil(v) {
		panic("display: " + who + " requires non-nil " + what)
	}
}

// text reads any string value.
func text[V ui.StringValue](v V, who, what string) func() string {
	need(v, who, what)
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	fixed := reflect.ValueOf(v).String()
	return func() string { return fixed }
}

// number reads any number value.
func number[V ui.FloatValue](v V, who, what string) func() float64 {
	need(v, who, what)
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

// flag reads any bool value.
func flag[V ui.BoolValue](v V, who, what string) func() bool {
	need(v, who, what)
	switch x := any(v).(type) {
	case func() bool:
		return x
	case ui.Reader[bool]:
		return x.Get
	}
	return reflect.ValueOf(v).Bool
}

// checked is v, panicking with text while ok refuses it.
func checked[T comparable](v func() T, ok func(T) bool, text string) *ui.Memo[T] {
	return ui.NewMemo(func() T {
		x := v()
		if !ok(x) {
			panic(text)
		}
		return x
	})
}

// finite reports whether v is finite.
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// natural reports whether n is not negative.
func natural(n int) bool { return n >= 0 }

// formatNumber writes a finite value in the viewer's region.
func formatNumber(value func() float64) func() string {
	return formatted(value, "display: number must be finite", i18n.NumberOptions{})
}

// formatMoney writes an amount with two decimals.
func formatMoney(value func() float64) func() string {
	return formatted(value, "display: money must be finite", i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2})
}

func formatted(value func() float64, bad string, o i18n.NumberOptions) func() string {
	c := ui.Current()
	return func() string {
		v := value()
		if !finite(v) {
			panic(bad)
		}
		return i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), v, o)
	}
}

// trend colors a change: up, down or none.
func trend(change float64) s.Color {
	switch {
	case change > 0:
		return s.Palette.Success
	case change < 0:
		return s.Palette.Danger
	}
	return s.Palette.TextMuted
}

// ticking is the time, read after each wait; zero stops.
func ticking(wait func(now time.Time) time.Duration) *ui.Signal[time.Time] {
	c := ui.Current()
	now := ui.NewSignal(c.Now())
	stop := func() {}
	var arm func()
	arm = func() {
		if d := wait(now.Peek()); d > 0 {
			stop = c.After(d, func() {
				now.Set(c.Now())
				arm()
			})
		}
	}
	arm()
	ui.OnCleanup(func() { stop() })
	return now
}

// initials returns up to two uppercase name initials.
func initials(name string) string {
	words := strings.Fields(name)
	if len(words) == 0 {
		panic("display: initials need a name")
	}
	out := make([]rune, 0, 2)
	for _, word := range words {
		for _, r := range word {
			out = append(out, unicode.ToUpper(r))
			break
		}
		if len(out) == 2 {
			break
		}
	}
	return string(out)
}

// nameColor gives a name one deterministic theme color.
func nameColor(name string) s.Color {
	palette := [...]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning}
	var hash uint32
	for _, r := range name {
		hash = hash*31 + uint32(r)
	}
	return palette[hash%uint32(len(palette))]
}

var circleBase = s.Of(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Overflow(s.Clip),
	s.FontWeight(s.Bold))

// avatarCircle draws an image or initials in a circle.
func avatarCircle(name func() string, image func() *ui.Bitmap, size float32) ui.Element {
	photo := ui.NewMemo(func() *ui.Bitmap {
		if image == nil {
			return nil
		}
		return image()
	})
	root := ui.Column().BaseStyle(circleBase, s.Size(size, s.Length(size))).Style(s.Dynamic(func() s.Attr {
		if photo.Get() != nil {
			return s.Of()
		}
		color := nameColor(name())
		return s.Of(s.Background(color.Alpha(0.16)), s.TextColor(color))
	})).Children(func() {
		ui.Show(func() bool { return photo.Get() != nil }, func() { cover(photo) }, func() {
			kit.Arrive(ui.Text(func() string { return initials(name()) }), kit.From{Fade: 1}, 0)
		})
	})
	return kit.Arrive(root, kit.From{Fade: 1}, 0)
}

// cover fills its parent with a picture, cross-fading new ones.
func cover(photo *ui.Memo[*ui.Bitmap]) {
	img := ui.Image(func() ui.ImageSource { return photo.Get() }).Fit(ui.Cover).
		Style(s.Width(s.Fill), s.Height(s.Fill)).ContentTransition(ui.ContentTransition{})
	kit.Arrive(img, kit.From{Fade: 1}, 0)
}
