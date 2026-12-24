// Package agent holds prompt, run and answer components.
package agent

import (
	"fmt"
	"math"
	"reflect"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// def fills an empty string with its default.
func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// need panics when a component's required value is nil.
func need(component, what string, v any) {
	if kit.IsNil(v) {
		panic(fmt.Sprintf("agent: %s requires non-nil %s", component, what))
	}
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

// str reads any string value.
func str[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	return always(reflect.ValueOf(v).String())
}

// flag follows any bool value.
func flag[V ui.BoolValue](v V) *ui.Memo[bool] {
	switch x := any(v).(type) {
	case func() bool:
		return ui.NewMemo(x)
	case ui.Reader[bool]:
		return ui.NewMemo(x.Get)
	}
	return ui.NewMemo(always(reflect.ValueOf(v).Bool()))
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
		return always(float64(r.Int()))
	}
	return always(r.Float())
}

// valid follows read; a bad value panics with bad's text.
func valid[T comparable](read func() T, ok func(T) bool, bad func(T) string) *ui.Memo[T] {
	m := ui.NewMemo(func() T {
		v := read()
		if !ok(v) {
			panic(bad(v))
		}
		return v
	})
	m.Peek()
	return m
}

// filledText follows read; an empty text panics with bad.
func filledText(read func() string, bad string) *ui.Memo[string] {
	return valid(read, func(v string) bool { return v != "" }, func(string) string { return bad })
}

// list is a checked list whose rows go by ID.
type list[T comparable] struct {
	all *ui.Memo[[]T]
	id  func(T) string
}

// listed checks read's list as it changes; name labels twins.
func listed[T comparable](read func() []T, id func(T) string, name string, check func([]T)) list[T] {
	all := ui.NewMemoFunc(func() []T {
		now := read()
		check(now)
		kit.Unique(now, id, name)
		return now
	}, nil)
	all.Peek()
	return list[T]{all, id}
}

// where keeps only some items.
func (l list[T]) where(keep func(T) bool) list[T] {
	return list[T]{ui.NewMemoFunc(func() []T {
		var some []T
		for _, it := range l.all.Get() {
			if keep(it) {
				some = append(some, it)
			}
		}
		return some
	}, nil), l.id}
}

func (l list[T]) empty() bool { return len(l.all.Get()) == 0 }

// index is where id stands, -1 for nowhere.
func (l list[T]) index(id string) int {
	for i, it := range l.all.Get() {
		if l.id(it) == id {
			return i
		}
	}
	return -1
}

// each keeps a row per ID; item follows the list.
func (l list[T]) each(row func(id string, item func() T)) {
	same := func(id string) string { return id }
	ui.For(func() []string {
		var ids []string
		for _, it := range l.all.Get() {
			ids = append(ids, l.id(it))
		}
		return ids
	}, same, func(id string) {
		var last T // for a row on its way out
		item := ui.NewMemo(func() T {
			if i := l.index(id); i >= 0 {
				last = l.all.Get()[i]
			}
			return last
		})
		row(id, item.Get)
	})
}

// offers reports whether pick is an item's ID or empty.
func offers[T any](all []T, id func(T) string, pick string) bool {
	found := pick == ""
	for _, it := range all {
		if id(it) == "" {
			return false
		}
		found = found || id(it) == pick
	}
	return found
}

// staggered lets rows made together arrive one after another.
func staggered(from kit.From, first, step time.Duration) func(row ui.Element) ui.Element {
	c, made := ui.Current(), 0
	return func(row ui.Element) ui.Element {
		if made == 0 {
			// It runs once this build is done.
			c.Post(func() { made = 0 })
		}
		delay := first + time.Duration(made)*step
		made++
		return kit.Arrive(row, from, delay)
	}
}

// looping runs 0 to 1 each period while on.
func looping(on func() bool, period time.Duration) *ui.Animated {
	x := ui.NewAnimated(0, ui.Animation{})
	ui.Watch(on, func(on, _ bool) {
		x.Jump(0)
		if on {
			x.Play([]ui.Keyframe{{}, {At: period, Value: 1}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		}
	})
	return x
}

// growing goes from 0 to 1 once.
func growing(d time.Duration) *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{}, {At: d, Value: 1, Ease: ui.EaseOut}})
}

// repaint paints e again as what reads reads changes.
func repaint(e ui.Element, reads func()) {
	ui.Effect(func() {
		reads()
		e.Repaint()
	})
}

// vote sets or clears a rating.
func vote(rating *ui.Signal[int], v int) {
	if rating.Peek() == v {
		v = 0
	}
	rating.Set(v)
}

// clock writes d as m:ss, or h:mm:ss past an hour.
func clock(d time.Duration) string {
	s := int64(d / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// prefixLines returns s through the end of its nth line.
func prefixLines(s string, n int) string {
	if n <= 0 {
		return ""
	}
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			n--
			if n == 0 {
				return s[:i+1]
			}
		}
	}
	return s
}
