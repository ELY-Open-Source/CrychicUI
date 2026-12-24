package chat

import (
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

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

// index is where id stands now, -1 for nowhere.
func (l list[T]) index(id string) int {
	return slices.IndexFunc(l.all.Peek(), func(it T) bool { return l.id(it) == id })
}

// each keeps a row per ID; item follows the list.
func (l list[T]) each(row func(id string, item func() T)) {
	ui.For(func() []string {
		var ids []string
		for _, it := range l.all.Get() {
			ids = append(ids, l.id(it))
		}
		return ids
	}, func(id string) string { return id }, func(id string) {
		var last T // for a row on its way out
		item := ui.NewMemo(func() T {
			for _, it := range l.all.Get() {
				if l.id(it) == id {
					last = it
				}
			}
			return last
		})
		row(id, item.Get)
	})
}

// offers reports whether pick is an item's ID or empty.
func offers[T any](all []T, id func(T) string, pick string) bool {
	return pick == "" || slices.ContainsFunc(all, func(it T) bool { return id(it) == pick })
}

// staggered lets rows made together arrive one after another.
func staggered(from kit.From, step time.Duration) func(row ui.Element) ui.Element {
	c, made := ui.Current(), 0
	return func(row ui.Element) ui.Element {
		if made == 0 {
			// It runs once this build is done.
			c.Post(func() { made = 0 })
		}
		delay := time.Duration(made) * step
		made++
		return kit.Arrive(row, from, delay)
	}
}
