// Package desktop holds desktop shell and window components.
package desktop

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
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

// needs panics on a nil value for the parameter what.
func needs(component, what string, v any) {
	if kit.IsNil(v) {
		panic(fmt.Sprintf("desktop: %s requires non-nil %s", component, what))
	}
}

// always is a value that never changes.
func always[T any](v T) func() T { return func() T { return v } }

// optional reads an option; nil is the zero value.
func optional[T any](read func() T) func() T {
	if read == nil {
		var zero T
		return always(zero)
	}
	return read
}

// pick follows on with one of two values.
func pick[T any](on func() bool, yes, no T) func() T {
	return func() T {
		if on() {
			return yes
		}
		return no
	}
}

// words reads any text value; nil is empty.
func words[V ui.StringValue](v V) func() string {
	if kit.IsNil(v) {
		return always("")
	}
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	return always(reflect.ValueOf(v).String())
}

// num reads any number; nil is NaN, outside every range.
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
		return always(float64(r.Int()))
	}
	return always(r.Float())
}

// whole reads a count; what is no count is -1.
func whole[V ui.FloatValue](v V) func() int {
	read := num(v)
	return func() int {
		n := math.Floor(read())
		if !(n >= 0 && n < math.MaxInt) {
			return -1
		}
		return int(n)
	}
}

func blank(s string) bool { return strings.TrimSpace(s) == "" }

func same(s string) string { return s }

func column[T any](list []T, of func(T) string) []string {
	out := make([]string, len(list))
	for i, it := range list {
		out[i] = of(it)
	}
	return out
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if blank(s) || seen[s] {
			panic(fmt.Sprintf("desktop: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// listed checks a list now and at each change.
func listed[T any, V ui.ListValue[T]](component, what string, list V, check func([]T)) func() []T {
	needs(component, what, list)
	read := kit.List[T](list)
	m := ui.NewMemoFunc(func() []T {
		all := read()
		check(all)
		return all
	}, nil)
	m.Peek()
	return m.Get
}

// find is the item with an ID, or zero.
func find[T any](list []T, id func(T) string, key string) (it T, ok bool) {
	if i := place(list, id, key); i >= 0 {
		return list[i], true
	}
	return it, false
}

// place is the index of an ID, or -1.
func place[T any](list []T, id func(T) string, key string) int {
	return slices.IndexFunc(list, func(it T) bool { return id(it) == key })
}

// each keeps a row per ID; item follows the list.
func each[T any](read func() []T, id func(T) string, row func(id string, item func() T)) {
	ui.For(func() []string { return column(read(), id) }, same, func(key string) {
		var last T // for a row on its way out
		row(key, ui.NewMemoFunc(func() T {
			if it, ok := find(read(), id, key); ok {
				last = it
			}
			return last
		}, nil).Get)
	})
}

// lines keeps a row per place, for lists without IDs.
func lines(read func() []string, row func(text func() string)) {
	ui.For(func() []int {
		all := make([]int, len(read()))
		for i := range all {
			all[i] = i
		}
		return all
	}, func(i int) int { return i }, func(i int) {
		last := ""
		row(func() string {
			if all := read(); i < len(all) {
				last = all[i]
			}
			return last
		})
	})
}

// share checks a 0 to 1 level.
func share(component, label string, v float32) {
	if math.IsNaN(float64(v)) || v < 0 || v > 1 {
		panic(fmt.Sprintf("desktop: %s %q needs a level 0 to 1, got %v", component, label, v))
	}
}

// shared follows a level, checked at each change.
func shared[V ui.FloatValue](component, label string, level V) *ui.Memo[float32] {
	read := num(level)
	m := ui.NewMemo(func() float32 {
		v := float32(read())
		share(component, label, v)
		return v
	})
	m.Peek()
	return m
}

// minute is the time, read again at each whole minute.
func minute() *ui.Signal[time.Time] {
	c := ui.Current()
	now, stop := ui.NewSignal(c.Now()), func() {}
	var arm func()
	arm = func() {
		at := now.Peek()
		stop = c.After(at.Truncate(time.Minute).Add(time.Minute).Sub(at), func() {
			now.Set(c.Now())
			arm()
		})
	}
	arm()
	ui.OnCleanup(func() { stop() })
	return now
}

// pulse is on for d after each fire.
func pulse(d time.Duration, on bool) (up *ui.Signal[bool], fire func()) {
	c, stop := ui.Current(), func() {}
	up = ui.NewSignal(on)
	hold := func() {
		stop()
		stop = c.After(d, func() { up.Set(false) })
	}
	if on {
		hold()
	}
	ui.OnCleanup(func() { stop() })
	return up, func() {
		up.Set(true)
		hold()
	}
}

// repaint paints e again as what get reads changes.
func repaint(e ui.Element, get func()) {
	ui.Effect(func() {
		get()
		e.Repaint()
	})
}
