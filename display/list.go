package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// spot is an item and its place in a list.
type spot[T any] struct {
	item  T
	index int
	last  bool
}

// listed is a checked list, its items found by ID.
type listed[T any] struct {
	ids []string
	at  map[string]spot[T]
}

// empty reports a fixed list without items.
func empty[T any](items any) bool {
	list, ok := items.([]T)
	return ok && len(list) == 0
}

// follow checks the IDs of items each time they change.
func follow[T any, V ui.ListValue[T]](who string, items V, id func(T) string) *ui.Memo[listed[T]] {
	read := kit.List[T](items)
	need(read, who, "items")
	return ui.NewMemoFunc(func() listed[T] {
		all := read()
		kit.Unique(all, id, "display: "+who)
		l := listed[T]{ids: make([]string, len(all)), at: make(map[string]spot[T], len(all))}
		for i, it := range all {
			l.ids[i] = id(it)
			l.at[l.ids[i]] = spot[T]{item: it, index: i, last: i == len(all)-1}
		}
		return l
	}, nil)
}

// find follows one ID; gone, it keeps its last item.
func find[T any](l *ui.Memo[listed[T]], id string) func() spot[T] {
	var held spot[T]
	return func() spot[T] {
		if now, ok := l.Get().at[id]; ok {
			held = now
		}
		return held
	}
}

// rows keeps one row per ID, made at place i.
func rows[T any](l *ui.Memo[listed[T]], row func(i int, at func() spot[T])) {
	ui.For(func() []string { return l.Get().ids }, same, func(id string) { row(l.Peek().at[id].index, find(l, id)) })
}

func same(id string) string { return id }
