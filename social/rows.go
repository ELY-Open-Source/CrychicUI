package social

import (
	"fmt"
	"maps"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// spot is an item and its place in a list.
type spot[T any] struct {
	item  T
	index int
}

// list is a checked list, its items found by ID.
type list[T any] struct {
	ids []string
	at  map[string]spot[T]
}

// unique panics on an empty or repeated id.
func unique(component string, ids []string) {
	seen := map[string]bool{}
	for _, id := range ids {
		if id == "" || seen[id] {
			panic(fmt.Sprintf("social: %s has an empty or repeated %q", component, id))
		}
		seen[id] = true
	}
}

func column[T any](all []T, of func(T) string) []string {
	out := make([]string, len(all))
	for i, it := range all {
		out[i] = of(it)
	}
	return out
}

// indexed follows read, finding its items by ID.
func indexed[T any](read func() []T, id func(T) string) *ui.Memo[list[T]] {
	return ui.NewMemoFunc(func() list[T] {
		all := read()
		l := list[T]{ids: column(all, id), at: make(map[string]spot[T], len(all))}
		for i, it := range all {
			l.at[l.ids[i]] = spot[T]{it, i}
		}
		return l
	}, nil)
}

// listed checks items on change; bad reports none.
func listed[T any, V ui.ListValue[T]](items V, id func(T) string, bad string, check func([]T)) *ui.Memo[list[T]] {
	read := kit.List[T](items)
	if fixed, ok := any(items).([]T); read == nil || ok && len(fixed) == 0 {
		panic(bad)
	}
	l := indexed(func() []T {
		all := read()
		check(all)
		return all
	}, id)
	l.Peek()
	return l
}

func userID(u User) string { return u.ID }

// people is a checked list of users.
func people[V ui.ListValue[User]](component, bad string, users V) *ui.Memo[list[User]] {
	return listed(users, userID, bad, func(all []User) {
		for _, u := range all {
			validUser(component, u)
		}
		unique(component, column(all, userID))
	})
}

// each keeps a row per ID; at follows its item.
func each[T any](l *ui.Memo[list[T]], row func(id string, at func() spot[T])) {
	ui.For(func() []string { return l.Get().ids }, func(id string) string { return id }, func(id string) {
		var held spot[T]
		row(id, func() spot[T] {
			// A row on its way out keeps what it showed.
			if now, ok := l.Get().at[id]; ok {
				held = now
			}
			return held
		})
	})
}

// needMap panics with bad whenever m holds no map.
func needMap(m *ui.Signal[map[string]bool], bad string) {
	if m == nil {
		panic(bad)
	}
	ui.Effect(func() {
		if m.Get() == nil {
			panic(bad)
		}
	})
}

// flip turns one entry of m and returns it.
func flip(m *ui.Signal[map[string]bool], id string) bool {
	next := maps.Clone(m.Peek())
	next[id] = !next[id]
	m.Set(next)
	return next[id]
}

// userList shows users in lit rows of the given padding.
func userList(users *ui.Memo[list[User]], pad float32, row func(id string, at func() spot[User])) {
	ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
		arrive := kit.Stagger()
		each(users, func(id string, at func() spot[User]) {
			arrive(ui.Box().BaseStyle(rowBase, s.Padding(pad)).Style(filled, lit, recolor, s.Radius(kit.Radius(1)))).
				Children(func() { row(id, at) })
		})
	})
}
