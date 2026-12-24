// Package home holds smart home components.
package home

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

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func always[T any](v T) func() T { return func() T { return v } }

// pick follows on with one of two values.
func pick[T any](on func() bool, yes, no T) func() T {
	return func() T {
		if on() {
			return yes
		}
		return no
	}
}

// num reads any number value; nil if it is nil.
func num[V ui.FloatValue](v V) func() float64 {
	if kit.IsNil(v) {
		return nil
	}
	switch x := any(v).(type) {
	case func() float64:
		return x
	case ui.Reader[float64]:
		return x.Get
	}
	r := reflect.ValueOf(v)
	if r.CanInt() {
		return always(float64(r.Int()))
	}
	return always(r.Float())
}

// valid follows read; a bad value panics with text.
func valid[T comparable](read func() T, ok func(T) bool, text string) *ui.Memo[T] {
	return ui.NewMemo(func() T {
		v := read()
		if !ok(v) {
			panic(text)
		}
		return v
	})
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("home: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

func column[T any](list []T, of func(T) string) []string {
	out := make([]string, len(list))
	for i, it := range list {
		out[i] = of(it)
	}
	return out
}

// rows is a checked list whose rows go by ID.
type rows[T comparable] struct {
	all *ui.Memo[[]T]
	id  func(T) string
}

// listed checks read's list whenever it changes; name labels twins.
func listed[T comparable](read func() []T, id func(T) string, name string, check func([]T)) rows[T] {
	return rows[T]{ui.NewMemoFunc(func() []T {
		list := read()
		check(list)
		kit.Unique(list, id, name)
		return list
	}, nil), id}
}

// find follows the item with an ID.
func (r rows[T]) find(id string) (T, bool) {
	for _, it := range r.all.Get() {
		if r.id(it) == id {
			return it, true
		}
	}
	var none T
	return none, false
}

// each keeps a row per ID; item follows the list.
func (r rows[T]) each(row func(id string, item func() T)) {
	same := func(id string) string { return id }
	ui.For(func() []string { return column(r.all.Get(), r.id) }, same, func(id string) {
		var last T // for a row on its way out
		item := ui.NewMemo(func() T {
			if it, ok := r.find(id); ok {
				last = it
			}
			return last
		})
		row(id, item.Get)
	})
}

// number groups a number for the current locale.
func number(n func() int) func() string {
	c := ui.Current()
	return func() string {
		return i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), n(), i18n.NumberOptions{Integer: true})
	}
}

// repaint paints e again as what get reads changes.
func repaint[T any](e ui.Element, get func() T) {
	ui.Effect(func() {
		get()
		e.Repaint()
	})
}

// grow follows share, rising from zero over d at first.
func grow(d time.Duration, share func() float32) *ui.Memo[float32] {
	rise := ui.Keyframes([]ui.Keyframe{{}, {At: d, Value: 1, Ease: ui.EaseOut}})
	at := ui.AnimateTo(share, ui.Smooth)
	return ui.NewMemo(func() float32 { return rise.Get() * at.Get() })
}

// spin runs 0 to 1 each period; zero rests.
func spin(period func() time.Duration) *ui.Animated {
	turn := ui.NewAnimated(0, ui.Animation{})
	ui.Watch(period, func(d, _ time.Duration) {
		if d == 0 {
			turn.Jump(0)
			return
		}
		turn.Play([]ui.Keyframe{{}, {At: d, Value: 1}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
	})
	return turn
}

// arc runs clockwise from a0 to a1 degrees.
func arc(cx, cy, r, a0, a1 float32) *ui.Path {
	var p ui.Path
	n := max(2, int(math.Abs(float64(a1-a0))/4))
	for i := 0; i <= n; i++ {
		a := float64(a0+(a1-a0)*float32(i)/float32(n)) * math.Pi / 180
		x, y := cx+r*float32(math.Sin(a)), cy-r*float32(math.Cos(a))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return &p
}

// ring is a circle path starting at the top, clockwise.
func ring(cx, cy, r float32) *ui.Path {
	return arc(cx, cy, r, 0, 360).Close()
}

// rounded clips fn to its box with the theme's corners.
func rounded(fn func(p *ui.Painter, r ui.Rect)) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) { kit.Inside(p.Theme().Radius, fn)(p, r) }
}

// glyph is a square Lucide icon.
func glyph[V s.LengthValue](name string, size V) ui.Element {
	return ui.Icon(icon.Must(name)).Style(s.Size(size), kept)
}

// swap is a glyph whose next mark pops in.
func swap[V s.LengthValue](mark func() string, size V) {
	ui.DynamicOn(mark, func(m string) { kit.Arrive(glyph(m, size), kit.From{Scale: 0.6, Fade: 1}, 0) })
}
