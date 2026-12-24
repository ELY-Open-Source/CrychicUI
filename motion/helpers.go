// Package motion holds entrances, text effects, loops and pointer motion.
package motion

import (
	"math"
	"reflect"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	centered = s.Of(s.Align(s.Center), s.Justify(s.Center))
	// over lays an element on its parent, taking no room.
	over = s.Position(s.Absolute)
	// piled is a grid whose children in cell overlap.
	piled = s.Columns(s.Tracks(s.Fr(1)))
	cell  = s.Of(s.ColumnStart(1), s.RowStart(1))
	bold  = s.FontWeight(s.Bold)

	fade = s.Of(moving(ui.Animation{Duration: 200 * time.Millisecond}, nil),
		s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))

	arrive = []ui.Keyframe{{Value: 0}, {At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}
	// forever repeats a sequence while built.
	forever = ui.KeyframeOptions{Repeat: ui.RepeatForever}
)

// moving animates looks, place and size; match may be nil.
func moving(a ui.Animation, match any) s.Attr {
	return ui.Animate(&ui.Transition{Animation: a, Match: match, Colors: true, Opacity: true, Shadow: true, Pose: true, Position: true, Size: true})
}

// replay drops first: a replay starts from the shown value.
func replay(d time.Duration, ease ui.Easing) []ui.Keyframe {
	return []ui.Keyframe{{Value: 0}, {At: time.Millisecond, Value: 0}, {At: d, Value: 1, Ease: ease}}
}

// replays plays frames now and each time run changes.
func replays(component string, run func() uint64, frames []ui.Keyframe) *ui.Animated {
	need(run, component, "run")
	x := ui.NewAnimated(frames[0].Value, ui.Animation{})
	ui.Watch(run, func(_, _ uint64) { x.Play(frames) })
	return x
}

// onChange calls fn each time run changes, not at first.
func onChange(component string, run func() uint64, fn func(run uint64)) {
	need(run, component, "run")
	first := true
	ui.Watch(run, func(n, _ uint64) {
		if first {
			first = false
			return
		}
		fn(n)
	})
}

// changing rests until run changes, then plays frames.
func changing(component string, run func() uint64, frames []ui.Keyframe) *ui.Animated {
	x := ui.NewAnimated(frames[0].Value, ui.Animation{})
	onChange(component, run, func(uint64) { x.Play(frames) })
	return x
}

// rising fades in from by DIP below.
func rising(k, by func() float32) s.Attr {
	return s.Of(ui.LiveOpacity(k), ui.LivePose(func() s.Transform { return s.Transform{Y: (1 - k()) * by()} }))
}

// pointing tells fn of pointer moves and leaving.
func pointing(root ui.Element, fn func(x, y float32, over bool)) {
	root.OnPointerMove(func(x, y float32) { fn(x, y, true) }).OnHover(func(in bool) {
		if !in {
			fn(0, 0, false)
		}
	})
}

// need panics when v is a nil func or signal.
func need(v any, component, what string) {
	if kit.IsNil(v) {
		panic("motion: " + component + " requires non-nil " + what)
	}
}

// words reads text; empty at first panics with want.
func words[V ui.StringValue](text V, want string) func() string {
	if kit.IsNil(text) {
		panic(want)
	}
	read := reader(text)
	if ui.Untrack(read) == "" {
		panic(want)
	}
	return read
}

// reader reads any text value, tracked.
func reader[V ui.StringValue](text V) func() string {
	switch x := any(text).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	fixed := reflect.ValueOf(text).String()
	return func() string { return fixed }
}

// number follows v, which must stay finite.
func number[V ui.FloatValue](component string, v V) func() float64 {
	need(v, component, "value")
	var read func() float64
	switch x := any(v).(type) {
	case func() float64:
		read = x
	case ui.Reader[float64]:
		read = x.Get
	default:
		fixed := reflect.ValueOf(v).Convert(reflect.TypeFor[float64]()).Float()
		read = func() float64 { return fixed }
	}
	return func() float64 {
		n := read()
		finite(component, n)
		return n
	}
}

// finite panics on NaN or infinite v.
func finite(component string, v float64) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		panic("motion: " + component + " needs finite numbers")
	}
}

// positive checks a size knob; zero means fallback.
func positive(component, field string, v float32, fallback func() float32) func() float32 {
	finite(component, float64(v))
	if v < 0 {
		panic("motion: " + component + " needs a positive " + field)
	}
	if v == 0 {
		return fallback
	}
	return func() float32 { return v }
}

// unit converts on to an animation target.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// identity is 0 through n-1 in order.
func identity(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// glyph is one drawn letter and its x offset.
type glyph struct {
	shape *ui.TextLayout
	x     float32
}

// headline is a laid out line and its letters.
type headline struct {
	letters []glyph
	w, h    float32
}

// letters lays out bold headline text letter by letter.
func letters(text func() string) *ui.Memo[headline] {
	c := ui.Current()
	return ui.NewMemoFunc(func() headline {
		look := s.Of(s.FontSize(c.Theme().Rem(1.5)), bold)
		whole := c.ShapeText(text(), look, 0)
		line := headline{w: whole.Width, h: whole.Height}
		runes := []rune(text())
		for i, r := range runes {
			line.letters = append(line.letters, glyph{c.ShapeText(string(r), look, 0), c.ShapeText(string(runes[:i]), look, 0).Width})
		}
		return line
	}, nil)
}
