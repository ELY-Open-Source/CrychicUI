package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// Item is one text of a list, or one action.
type Item struct {
	// ID stays the same for the life of an item.
	ID   string
	Text string
}

func itemID(it Item) string { return it.ID }

func same[K comparable](k K) K { return k }

// spot is an item and its place among count.
type spot[T any] struct {
	item         T
	index, count int
}

// listed is a checked list, its items found by key.
type listed[T any, K comparable] struct {
	keys []K
	at   map[K]spot[T]
}

// list reads items, which must not be nil.
func list[T any, V ui.ListValue[T]](component string, items V) func() []T {
	need(items, component, "items")
	return kit.List[T](items)
}

// empty reports a fixed list without items.
func empty[T any](items any) bool {
	all, ok := items.([]T)
	return ok && len(all) == 0
}

// follow checks the keys each time the list changes.
func follow[T any, K comparable](component string, read func() []T, key func(T) K) *ui.Memo[listed[T, K]] {
	return ui.NewMemoFunc(func() listed[T, K] {
		all := read()
		kit.Unique(all, key, "motion: "+component)
		l := listed[T, K]{keys: make([]K, len(all)), at: make(map[K]spot[T], len(all))}
		for i, it := range all {
			l.keys[i] = key(it)
			l.at[l.keys[i]] = spot[T]{it, i, len(all)}
		}
		return l
	}, nil)
}

// find follows one key; gone, it keeps its last item.
func find[T any, K comparable](l *ui.Memo[listed[T, K]], k K) func() spot[T] {
	var held spot[T]
	return func() spot[T] {
		if now, ok := l.Get().at[k]; ok {
			held = now
		}
		return held
	}
}

// each keeps a row per key while its item changes.
func each[T any, K comparable](l *ui.Memo[listed[T, K]], row func(k K, at func() spot[T])) {
	ui.For(func() []K { return l.Get().keys }, same[K], func(k K) { row(k, find(l, k)) })
}

// inner remakes a row's content only as its item changes.
func inner[T any, K comparable](at func() spot[T], key func(T) K, show func(T)) func() {
	return func() { ui.For(func() []T { return []T{at().item} }, key, show) }
}

// distinct panics unless every item has its own text.
func distinct(component string, items []Item) {
	seen := make(map[string]bool, len(items))
	for _, it := range items {
		if it.Text == "" || seen[it.Text] {
			panic("motion: " + component + " items need distinct text")
		}
		seen[it.Text] = true
	}
}

// identified panics on an empty ID, which means no item.
func identified(component, id string) {
	if id == "" {
		panic("motion: " + component + " requires non-empty item ID")
	}
}
