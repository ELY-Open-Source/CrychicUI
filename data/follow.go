package data

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// Item is a line of text with a lasting ID.
type Item struct{ ID, Text string }

func itemID(it Item) string { return it.ID }

// who names a component and its caller's label.
func who(component, label string) string { return fmt.Sprintf("data: %s %q", component, label) }

// feed reads a checked list and its items' places.
type feed[T any, K comparable] struct {
	key    func(T) K
	all    func() []T
	places func() map[K]int
}

// follow checks items now and on each change.
func follow[T any, K comparable, V ui.ListValue[T]](name, bad string, items V, key func(T) K, check func([]T)) feed[T, K] {
	read := kit.List[T](items)
	if read == nil {
		panic(bad)
	}
	kit.Unique(nil, key, name)
	all := ui.NewMemoFunc(func() []T {
		now := read()
		if check != nil {
			check(now)
		}
		kit.Unique(now, key, name)
		return now
	}, nil)
	places := ui.NewMemoFunc(func() map[K]int {
		at := make(map[K]int, len(all.Get()))
		for i, it := range all.Get() {
			at[key(it)] = i
		}
		return at
	}, nil)
	ui.Untrack(all.Get)
	return feed[T, K]{key, all.Get, places.Get}
}

// owned follows items of the library, whose IDs hold text.
func owned[T any, V ui.ListValue[T]](name, bad string, items V, id func(T) string, check func([]T)) feed[T, string] {
	return follow(name, bad, items, id, func(all []T) {
		if check != nil {
			check(all)
		}
		withIDs(name, all, id)
	})
}

// some is owned, panicking when it starts empty.
func some[T any, V ui.ListValue[T]](name, bad string, items V, id func(T) string, check func([]T)) feed[T, string] {
	f := owned(name, bad, items, id, check)
	if len(ui.Untrack(f.all)) == 0 {
		panic(bad)
	}
	return f
}

// withIDs refuses the ID that stands for no choice.
func withIDs[T any](name string, all []T, id func(T) string) {
	if slices.ContainsFunc(all, func(it T) bool { return id(it) == "" }) {
		panic(name + " requires non-empty item ID")
	}
}

// rows makes a row per item, anew as it changes.
func (f feed[T, K]) rows(row func(it T)) { ui.For(f.all, f.key, row) }

// each makes a row per key; now follows its item.
func (f feed[T, K]) each(row func(k K, now func() T)) {
	keys := ui.NewMemoFunc(func() []K {
		keys := []K{}
		for _, it := range f.all() {
			keys = append(keys, f.key(it))
		}
		return keys
	}, slices.Equal[[]K])
	ui.For(keys, func(k K) K { return k }, func(k K) {
		// A row on its way out keeps its last item.
		var last T
		row(k, func() T {
			if i, ok := f.places()[k]; ok {
				last = f.all()[i]
			}
			return last
		})
	})
}

// place follows where k is, from 0.
func (f feed[T, K]) place(k K) func() int {
	last := 0
	return func() int {
		if i, ok := f.places()[k]; ok {
			last = i
		}
		return last
	}
}

// index is where k is now, -1 for nowhere.
func (f feed[T, K]) index(k K) int {
	if i, ok := ui.Untrack(f.places)[k]; ok {
		return i
	}
	return -1
}

// after is a row's delay in a stagger.
func (f feed[T, K]) after(k K, step time.Duration) time.Duration {
	return time.Duration(max(f.index(k), 0)) * step
}

// one panics unless chosen is empty or an item.
func one[T any](bad string, f feed[T, string], chosen *ui.Signal[string]) {
	needs(bad, func() bool {
		_, ok := f.places()[chosen.Get()]
		return ok || chosen.Get() == ""
	})
}

// needs panics with bad now or once ok fails.
func needs(bad string, ok func() bool) {
	check := func() {
		if !ok() {
			panic(bad)
		}
	}
	ui.Untrack(func() bool { check(); return true })
	ui.Effect(check)
}

// choose sets a new choice, tells root and plays cue.
func choose(root ui.Element, chosen *ui.Signal[string], id string, cue sound.Cue, log func()) {
	if chosen.Peek() == id {
		return
	}
	chosen.Set(id)
	root.SetChanged()
	sound.Play(cue)
	log()
}

// unique checks items' texts are non-empty and distinct.
func unique[T any](component, label string, items []T, text func(T) string) {
	seen := map[string]bool{}
	for _, it := range items {
		if t := text(it); t == "" || seen[t] {
			panic(fmt.Sprintf("data: %s %q items need distinct text", component, label))
		} else {
			seen[t] = true
		}
	}
}

func same(text string) string { return text }

// named checks sibling names are distinct, without "/".
func named[T any](component, label string, items []T, name func(T) string) {
	seen := map[string]bool{}
	for _, it := range items {
		if n := name(it); n == "" || strings.Contains(n, "/") || seen[n] {
			panic(fmt.Sprintf("data: %s %q names need text, no /, and no twins", component, label))
		} else {
			seen[n] = true
		}
	}
}
