package choice

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// who names a component and its caller's label.
func who(component, label string) string { return fmt.Sprintf("%s %q", component, label) }

func same(item string) string { return item }

// needs panics with text now or once ok fails.
func needs(ok func() bool, text string) {
	check := func() {
		if !ok() {
			panic("choice: " + text)
		}
	}
	ui.Untrack(func() bool { check(); return true })
	ui.Effect(check)
}

// options reads list, checking it on each change.
func options[V ui.ListValue[string]](component string, list V) func() []string {
	return listed(component, kit.List[string](list), func(now []string) { distinct(component, now) })
}

// listed is read, checked now and on each change.
func listed[T any](component string, read func() []T, check func([]T)) func() []T {
	if read == nil {
		panic("choice: " + component + " needs items")
	}
	items := ui.NewMemoFunc(func() []T {
		now := read()
		check(now)
		return now
	}, nil)
	ui.Untrack(items.Get)
	return items.Get
}

// entries are items with distinct names and IDs.
func entries[T any](component string, read func() []T, id, name func(T) string, check func(T)) func() []T {
	return listed(component, read, func(now []T) {
		names := make([]string, len(now))
		for i, it := range now {
			if check != nil {
				check(it)
			}
			names[i] = name(it)
		}
		distinct(component, names)
		kit.Unique(now, id, "choice: "+component)
	})
}

// oneOf panics with text unless selected is an item's ID.
func oneOf[T any](text, label string, items func() []T, id func(T) string, selected *ui.Signal[string]) {
	if label == "" || selected == nil {
		panic("choice: " + text)
	}
	needs(func() bool { return place(items(), id, selected.Get()) >= 0 }, text)
}

// place is the index of the item keyed key.
func place[T any](items []T, id func(T) string, key string) int {
	return slices.IndexFunc(items, func(it T) bool { return id(it) == key })
}

// within panics with text unless lo <= value <= hi.
func within(text, label string, value *ui.Signal[int], lo, hi int) {
	if label == "" || value == nil {
		panic("choice: " + text)
	}
	needs(func() bool { return value.Get() >= lo && value.Get() <= hi }, text)
}

// distinct panics unless items are non-empty and unique.
func distinct(component string, items []string) {
	if len(items) == 0 {
		panic("choice: " + component + " needs items")
	}
	for i, item := range items {
		if item == "" || slices.Contains(items[:i], item) {
			panic("choice: " + component + " needs distinct, non-empty items")
		}
	}
}

// subset panics unless selected holds distinct items.
func subset(component string, items func() []string, selected *ui.Signal[[]string]) {
	if selected == nil {
		panic("choice: " + component + " needs a selection")
	}
	needs(func() bool {
		all, now := items(), selected.Get()
		for i, item := range now {
			if !slices.Contains(all, item) || slices.Contains(now[:i], item) {
				return false
			}
		}
		return true
	}, component+" selection holds an unknown or repeated item")
}

// holds reports whether item is among those selected.
func holds(selected *ui.Signal[[]string], item string) func() bool {
	return func() bool { return slices.Contains(selected.Get(), item) }
}

// flip adds item when absent and removes it when present.
func flip(items []string, item string) []string {
	if i := slices.Index(items, item); i >= 0 {
		return slices.Delete(slices.Clone(items), i, i+1)
	}
	return append(slices.Clone(items), item)
}
