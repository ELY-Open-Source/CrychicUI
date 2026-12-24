package layout

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	filled   = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	rowed    = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	equal    = s.Of(s.Grow(1), s.Basis(0))
	sideways = s.Of(s.Direction(s.Horizontal), s.Overflow(s.ScrollX))
	iconSize = s.Of(s.Size(16, 16), s.NoShrink(true))
	covered  = s.Of(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0))
	hairs    = s.Of(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))

	brisk = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}
	fade  = ui.Animation{Spring: ui.Snappy.Spring, NonMotion: true}
	// sized and gliding ease layout changes; springy bounces a little.
	sized   = ui.Animate(&ui.Transition{Animation: brisk, Size: true})
	gliding = ui.Animate(&ui.Transition{Animation: brisk, Position: true, Size: true})
	springy = ui.Animate(&ui.Transition{Animation: ui.Snappy, Size: true})
	// folds takes a box's height in and out.
	folds = s.Of(s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true)))
)

// need panics when a component's required part is nil.
func need(component, part string, v any) {
	if kit.IsNil(v) {
		panic(fmt.Sprintf("layout: %s requires non-nil %s", component, part))
	}
}

// titled names a component with its title, read once.
func titled[V ui.StringValue](component string, title V) string {
	var name string
	switch x := any(title).(type) {
	case func() string:
		name = ui.Untrack(x)
	case ui.Reader[string]:
		name = x.Peek()
	default:
		name = reflect.ValueOf(title).String()
	}
	return fmt.Sprintf("%s %q", component, name)
}

// finite reports v is neither NaN nor infinite.
func finite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }

// number reads any number a component follows.
func number[V ui.FloatValue](v V) func() float32 {
	switch x := any(v).(type) {
	case func() float64:
		return func() float32 { return float32(x()) }
	case ui.Reader[float64]:
		return func() float32 { return float32(x.Get()) }
	}
	n := float32(reflect.ValueOf(v).Convert(reflect.TypeFor[float64]()).Float())
	return func() float32 { return n }
}

// units follows n theme units, checked under name.
func units[V ui.FloatValue](name string, n V) func() float32 {
	c, read := ui.Current(), number(n)
	return func() float32 {
		v := read()
		if !finite(v) || v < 0 {
			panic("layout: " + name + " must be finite and non-negative")
		}
		return c.Theme().Space(v)
	}
}

// each makes a row for every item, its keys checked.
func each[T any, K comparable, V ui.ListValue[T]](component string, items V, key func(T) K, row func(T)) {
	name := "layout: " + component
	// A caller's own read may use a nil key first.
	kit.Unique(nil, key, name)
	read := kit.List[T](items)
	ui.For(func() []T {
		all := read()
		kit.Unique(all, key, name)
		return all
	}, key, row)
}

// index finds it in all by its key.
func index[T any, K comparable](all []T, key func(T) K, it T) int {
	k := key(it)
	return slices.IndexFunc(all, func(o T) bool { return key(o) == k })
}

// least is a scale near 0, which means unset.
const least = 1e-6

// grow eases a line's length from nothing to whole.
func grow() *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
}
