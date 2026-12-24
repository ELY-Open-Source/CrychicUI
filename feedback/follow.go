package feedback

import (
	"reflect"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// words reads any text value.
func words[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	fixed := reflect.ValueOf(v).String()
	return func() string { return fixed }
}

// flag reads any bool value.
func flag[V ui.BoolValue](v V) func() bool {
	switch x := any(v).(type) {
	case func() bool:
		return x
	case ui.Reader[bool]:
		return x.Get
	}
	fixed := reflect.ValueOf(v).Bool()
	return func() bool { return fixed }
}

// number reads any number value.
func number[V ui.FloatValue](v V) func() float64 {
	switch x := any(v).(type) {
	case func() float64:
		return x
	case ui.Reader[float64]:
		return x.Get
	}
	r := reflect.ValueOf(v)
	if r.CanInt() {
		n := float64(r.Int())
		return func() float64 { return n }
	}
	fixed := r.Float()
	return func() float64 { return fixed }
}

// inUnit panics unless v is within 0 and 1.
func inUnit(component string, v float64) {
	if !(v >= 0 && v <= 1) {
		panic("feedback: " + component + " needs a value from 0 to 1")
	}
}

// fraction follows v, called what, panicking outside 0 to 1.
func fraction[V ui.FloatValue](component, label, what string, v V) *ui.Memo[float64] {
	needed(component, label, what, v)
	read := number(v)
	return ui.NewMemo(func() float64 {
		x := read()
		inUnit(component, x)
		return x
	})
}

// upTo follows v and panics outside 0 to most.
func upTo[T ~int | ~uint8](v func() T, most T, text string) *ui.Memo[T] {
	return ui.NewMemo(func() T {
		x := v()
		if x < 0 || x > most {
			panic(text)
		}
		return x
	})
}

// eases follows v as a says, from where it starts.
func eases(v *ui.Memo[float64], a ui.Animation) *ui.Animated {
	return ui.AnimateTo(func() float32 { return float32(v.Get()) }, a)
}

// countdown follows the seconds left until at, rounded up.
func countdown(at *ui.Memo[time.Time]) *ui.Signal[int64] {
	c, left := ui.Current(), ui.NewSignal(int64(0))
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	var count func()
	count = func() {
		stop()
		d := at.Peek().Sub(c.Now())
		if d <= 0 {
			left.Set(0)
			return
		}
		secs := d / time.Second
		if d%time.Second != 0 {
			secs++
		}
		left.Set(int64(secs))
		stop = c.After(d-(secs-1)*time.Second, count)
	}
	ui.Watch(at.Get, func(time.Time, time.Time) { count() })
	return left
}

// table is a checked list, its items found by ID.
type table[T any] struct {
	ids []string
	at  map[string]T
}

// tabled follows list and checks it at each change.
func tabled[T any, V ui.ListValue[T]](list V, name string, id func(T) string, check func([]T)) *ui.Memo[table[T]] {
	read := kit.List[T](list)
	return ui.NewMemoFunc(func() table[T] {
		items := read()
		check(items)
		kit.Unique(items, id, name)
		all := table[T]{at: make(map[string]T, len(items))}
		for _, it := range items {
			all.ids = append(all.ids, id(it))
			all.at[id(it)] = it
		}
		return all
	}, nil)
}

// rows makes a row per ID; now follows its item.
func rows[T comparable](all *ui.Memo[table[T]], row func(id string, now *ui.Memo[T])) {
	ui.For(func() []string { return all.Get().ids }, func(id string) string { return id }, func(id string) {
		last := all.Peek().at[id]
		row(id, ui.NewMemo(func() T {
			// A row on its way out keeps what it showed.
			if v, ok := all.Get().at[id]; ok {
				last = v
			}
			return last
		}))
	})
}

// named reads a label, which must start with text.
func named[V ui.StringValue](component string, label V) func() string {
	needed(component, "", "label", label)
	read := words(label)
	if ui.Untrack(read) == "" {
		panic("feedback: " + component + " needs a label")
	}
	return read
}
