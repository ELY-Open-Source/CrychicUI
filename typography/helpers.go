// Package typography holds text components, from headings to key caps.
package typography

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle replaces a row's own look, so each states it.
var (
	row    = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	button = s.Of(row, s.Justify(s.Center), s.NoShrink(true))
	filled = s.Width(s.Fill)
	hugged = s.AlignSelf(s.Start)
	bold   = s.FontWeight(s.Bold)
	accent = s.TextColor(s.Palette.Accent)
)

const nilValue = "typography: %s requires non-nil %s"

// need panics if v is nil, naming the label.
func need[L ui.StringValue](component string, label L, param string, v any) {
	if !kit.IsNil(v) {
		return
	}
	if text := ui.Untrack(str(label)); text != "" {
		component += " " + strconv.Quote(text)
	}
	panic(fmt.Sprintf(nilValue, component, param))
}

// str reads any text value.
func str[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	text := reflect.ValueOf(v).String()
	return func() string { return text }
}

// num reads any number value.
func num[V ui.FloatValue](v V) func() float64 {
	switch x := any(v).(type) {
	case func() float64:
		return x
	case ui.Reader[float64]:
		return x.Get
	}
	n := reflect.ValueOf(v).Convert(reflect.TypeFor[float64]()).Float()
	return func() float64 { return n }
}

// finiteNumber rejects NaN and infinities.
func finiteNumber(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// formatLocale follows the viewer's regional format.
func formatLocale() func() string {
	c := ui.Current()
	return func() string { return c.Region().Get().FormatLocale(c.Locale()) }
}

// crossFade fades an element's text from old to new.
func crossFade(e ui.Element) ui.Element { return e.ContentTransition(ui.ContentTransition{}) }

// reveal eases from 0 to 1; fades ignore Reduce Motion.
func reveal(d time.Duration, fade bool) *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{}, {At: d, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{NonMotion: fade})
}

// repaints paints e again as v moves.
func repaints(e ui.Element, v *ui.Animated) {
	ui.Effect(func() {
		v.Get()
		e.Repaint()
	})
}

// Item is one text of a list or of prose.
type Item struct {
	// ID stays the same for the life of an item.
	ID   string
	Text string
}

func itemID(it Item) string { return it.ID }

// place is an item and its index in the list.
type place[T any] struct {
	item  T
	index int
}

// each keeps an item's row while its text changes.
func each[T any](component string, items func() []T, id func(T) string, build func(at func() place[T], index int)) {
	places := ui.NewMemoFunc(func() map[string]place[T] {
		at := map[string]place[T]{}
		for i, it := range items() {
			at[id(it)] = place[T]{it, i}
		}
		return at
	}, nil)
	ui.For(func() []string {
		list := items()
		kit.Unique(list, id, "typography: "+component)
		ids := make([]string, len(list))
		for i, it := range list {
			ids[i] = id(it)
		}
		return ids
	}, func(id string) string { return id }, func(id string) {
		at := func() place[T] { return places.Get()[id] }
		build(at, ui.Untrack(at).index)
	})
}
