// Package account holds account and billing components.
package account

import (
	"fmt"
	"math"
	"net/mail"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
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

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func validEmail(s string) bool {
	_, err := mail.ParseAddress(s)
	return err == nil
}

// needs panics on a nil value for the parameter what.
func needs(component, what string, v any) {
	if kit.IsNil(v) {
		panic("account: " + component + " requires non-nil " + what)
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

// str reads any string value; nil if it is nil.
func str[V ui.StringValue](v V) func() string {
	if kit.IsNil(v) {
		return nil
	}
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	return always(reflect.ValueOf(v).String())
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

// flag reads any on/off value; nil if it is nil.
func flag[V ui.BoolValue](v V) func() bool {
	if kit.IsNil(v) {
		return nil
	}
	switch x := any(v).(type) {
	case func() bool:
		return x
	case ui.Reader[bool]:
		return x.Get
	}
	return always(reflect.ValueOf(v).Bool())
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("account: %s item %q is blank or repeated", component, s))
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

func same(s string) string { return s }

// rows is a checked list whose rows go by ID.
type rows[T comparable] struct {
	all *ui.Memo[[]T]
	id  func(T) string
}

// listed checks read's list, then its IDs, at each change.
func listed[T comparable](component string, read func() []T, id func(T) string, check func([]T)) rows[T] {
	return rows[T]{ui.NewMemoFunc(func() []T {
		list := read()
		check(list)
		unique(component, column(list, id))
		return list
	}, nil), id}
}

func (r rows[T]) empty() bool { return len(r.all.Get()) == 0 }

func (r rows[T]) count(ok func(T) bool) int {
	n := 0
	for _, it := range r.all.Get() {
		if ok(it) {
			n++
		}
	}
	return n
}

// size writes how many rows there are.
func (r rows[T]) size() string { return fmt.Sprint(len(r.all.Get())) }

// at is the place of an ID; -1 is none.
func (r rows[T]) at(id string) int {
	return slices.IndexFunc(r.all.Get(), func(it T) bool { return r.id(it) == id })
}

// index is at, for handlers.
func (r rows[T]) index(id string) int { return ui.Untrack(func() int { return r.at(id) }) }

// each keeps a row per ID; item follows the list.
func (r rows[T]) each(row func(id string, item func() T)) {
	ui.For(func() []string { return column(r.all.Get(), r.id) }, same, func(id string) {
		var last T // for a row on its way out
		item := ui.NewMemo(func() T {
			if i := r.at(id); i >= 0 {
				last = r.all.Get()[i]
			}
			return last
		})
		row(id, item.Get)
	})
}

// change edits a copy of the item at i.
func change[T any](list *ui.Signal[[]T], i int, fn func(*T)) {
	next := slices.Clone(list.Peek())
	fn(&next[i])
	list.Set(next)
}

// remove drops the item at i from a copy.
func remove[T any](list *ui.Signal[[]T], i int) {
	list.Set(slices.Delete(slices.Clone(list.Peek()), i, i+1))
}

// choose sets v on a click that changes the choice.
func choose[T comparable](root, b ui.Element, chosen *ui.Signal[T], v T, cue sound.Cue, log func()) {
	b.OnClick(func() {
		if chosen.Peek() == v {
			return
		}
		chosen.Set(v)
		root.SetChanged()
		sound.Play(cue)
		log()
	})
}

// repaint paints e again as what get reads changes.
func repaint(e ui.Element, get func()) {
	ui.Effect(func() {
		get()
		e.Repaint()
	})
}

// ticking is the time, read after each wait; zero stops.
func ticking(wait func(now time.Time) time.Duration) *ui.Signal[time.Time] {
	c := ui.Current()
	now, stop := ui.NewSignal(c.Now()), func() {}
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
