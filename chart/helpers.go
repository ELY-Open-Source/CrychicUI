// Package chart draws data with MyGo's ui/chart.
package chart

import (
	"fmt"
	"math"
	"reflect"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tone is series i's color: theme hues, lighter each lap.
func tone(t *ui.Theme, i int) s.Color {
	base := []s.Color{t.Accent, t.Success, t.Warning, t.Danger}
	return base[i%len(base)].Mix(t.Background, 0.35*float32(i/len(base)%3))
}

// toned follows series i's color in the theme.
func toned(i int) func() s.Color {
	c := ui.Current()
	return func() s.Color { return tone(c.Theme(), i) }
}

// finite panics on NaN or infinite values.
func finite(component, label string, vs ...float64) {
	for _, v := range vs {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			panic(fmt.Sprintf("chart: %s %q values must be finite", component, label))
		}
	}
}

// chosen keeps a selection at -1 or below n.
func chosen(component, label string, at *ui.Signal[int], n func() int) {
	bad := func() string {
		return fmt.Sprintf("chart: %s %q needs a choice from -1 to %d", component, label, n()-1)
	}
	if at == nil {
		panic(ui.Untrack(bad))
	}
	ui.Effect(func() {
		if i := at.Get(); i < -1 || i >= n() {
			panic(bad())
		}
	})
}

// laid is a chart's data; bad first data panics here.
func laid[D any](comp, label string, at *ui.Signal[int], n func(d D) int, lay func() D) *ui.Memo[D] {
	data := ui.NewMemoFunc(lay, nil)
	data.Peek()
	chosen(comp, label, at, func() int { return n(data.Get()) })
	return data
}

// pick selects i on a click.
func pick(root ui.Element, at *ui.Signal[int], i int, component string) {
	sound.Play(sound.Select)
	if at.Peek() == i {
		return
	}
	at.Set(i)
	root.SetChanged()
	kit.Log(component, "chose", "index", i)
}

// def fills an empty copy field.
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// height is h, or the default for zero.
func height(h float32) s.Attr {
	if h < 0 || math.IsNaN(float64(h)) || math.IsInf(float64(h), 0) {
		panic("chart: Height must be finite and not negative")
	}
	if h == 0 {
		return s.Height(kit.Space(56))
	}
	return s.Height(h)
}

// side is size v, or units of spacing for zero.
func side(comp, label string, v, units float32) func() float32 {
	if v < 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		panic(fmt.Sprintf("chart: %s %q sizes must be finite and not negative", comp, label))
	}
	if v == 0 {
		return kit.Space(units)
	}
	return func() float32 { return v }
}

// list reads any list value; a nil one is empty.
func list[T any, V ui.ListValue[T]](v V) func() []T {
	if read := kit.List[T](v); read != nil {
		return read
	}
	return func() []T { return nil }
}

// number reads any float value; a nil one is NaN.
func number[V ui.FloatValue](v V) func() float64 {
	if kit.IsNil(v) {
		return math.NaN
	}
	switch x := any(v).(type) {
	case func() float64:
		return x
	case ui.Reader[float64]:
		return x.Get
	}
	n := reflect.ValueOf(v).Convert(reflect.TypeFor[float64]()).Float()
	return func() float64 { return n }
}

// one reads a series, empty for a nil func.
func one(read func() Series) Series {
	if read == nil {
		return Series{}
	}
	return read()
}

// nth is vs[i], or zero for a leaving row.
func nth[T any](vs []T, i int) T {
	if i < 0 || i >= len(vs) {
		var zero T
		return zero
	}
	return vs[i]
}

// named checks names are non-empty and distinct.
func named(component, label string, names []string) {
	if label == "" || len(names) == 0 {
		panic(fmt.Sprintf("chart: %s needs a label and names", component))
	}
	seen := map[string]bool{}
	for _, n := range names {
		if n == "" || seen[n] {
			panic(fmt.Sprintf("chart: %s %q names need text and no twins", component, label))
		}
		seen[n] = true
	}
}

// unit is 1 for true.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// minTime is the earlier of a and b.
func minTime(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

// maxTime is the later of a and b.
func maxTime(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
