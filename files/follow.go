package files

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// table is a checked list, its items found by ID.
type table[T any] struct {
	ids []string
	at  map[string]T
}

func (t table[T]) place(id string) int { return slices.Index(t.ids, id) }

// tabled follows read and checks it at each change.
func tabled[T any](component, label string, read func() []T, id func(T) string, check func([]T)) *ui.Memo[table[T]] {
	name := fmt.Sprintf("files: %s %q", component, label)
	all := ui.NewMemoFunc(func() table[T] {
		items := read()
		check(items)
		t := table[T]{at: make(map[string]T, len(items))}
		for _, it := range items {
			if id(it) == "" {
				panic(name + " requires non-empty item ID")
			}
			t.ids = append(t.ids, id(it))
			t.at[id(it)] = it
		}
		kit.Unique(items, id, name)
		return t
	}, nil)
	all.Peek()
	return all
}

// follow is tabled for a list that starts filled.
func follow[T any, V ui.ListValue[T]](component, label, text string, list V, id func(T) string, check func([]T)) *ui.Memo[table[T]] {
	read := kit.List[T](list)
	if label == "" || read == nil {
		panic(text)
	}
	all := tabled(component, label, read, id, check)
	if len(all.Peek().ids) == 0 {
		panic(text)
	}
	return all
}

// filed follows files, distinct by folder and name.
func filed[V ui.ListValue[FileItem]](component, label string, list V) *ui.Memo[table[FileItem]] {
	return follow(component, label, fmt.Sprintf("files: %s needs a label and files", component), list, fileID, func(now []FileItem) {
		for _, f := range now {
			validFile(component, f)
		}
		unique(component, label, now)
	})
}

// find follows one ID; gone, it keeps its last item.
func find[T comparable](all *ui.Memo[table[T]], id string) *ui.Memo[T] {
	last := all.Peek().at[id]
	return ui.NewMemo(func() T {
		if v, ok := all.Get().at[id]; ok {
			last = v
		}
		return last
	})
}

// rows makes a row per ID; now follows its item.
func rows[T comparable](all *ui.Memo[table[T]], row func(id string, now *ui.Memo[T])) {
	ui.For(func() []string { return all.Get().ids }, same, func(id string) { row(id, find(all, id)) })
}

// needs panics with text now or once ok fails.
func needs(ok func() bool, text string) {
	check := func() {
		if !ok() {
			panic(text)
		}
	}
	ui.Untrack(func() bool { check(); return true })
	ui.Effect(check)
}

// oneOf panics with text unless selected is empty or listed.
func oneOf[T any](all *ui.Memo[table[T]], selected *ui.Signal[string], text string) {
	if selected == nil {
		panic(text)
	}
	needs(func() bool {
		id := selected.Get()
		return id == "" || all.Get().place(id) >= 0
	}, text)
}

// known panics with text once v passes the last choice.
func known[T ~uint8](v *ui.Signal[T], most T, text string) {
	if v == nil {
		panic(text)
	}
	needs(func() bool { return v.Get() <= most }, text)
}

// pick has a click on e set v once.
func pick[T comparable](root, e ui.Element, v *ui.Signal[T], choice T, cue sound.Cue, log func()) ui.Element {
	return e.OnClick(func() {
		if v.Peek() == choice {
			return
		}
		v.Set(choice)
		root.SetChanged()
		sound.Play(cue)
		log()
	})
}

// is reports whether v holds choice.
func is[T comparable](v *ui.Signal[T], choice T) func() bool {
	return func() bool { return v.Get() == choice }
}

// checked follows read and panics with text unless ok holds.
func checked[T comparable](read func() T, ok func(T) bool, text string) *ui.Memo[T] {
	m := ui.NewMemo(func() T {
		v := read()
		if !ok(v) {
			panic(text)
		}
		return v
	})
	m.Peek()
	return m
}

func notNegative(n int64) bool { return n >= 0 }
