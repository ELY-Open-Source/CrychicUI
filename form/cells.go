package form

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// cell reads and writes one value the caller owns.
type cell[T any] struct {
	get func() T
	set func(T)
}

func whole[T any](value *ui.Signal[T]) cell[T] {
	return cell[T]{value.Get, func(v T) { value.Set(v) }}
}

// piece edits part of a cell through its own signal.
func piece[T any, P comparable](root ui.Element, from cell[T], of func(*T) *P, control func(*ui.Signal[P]) ui.Element) ui.Element {
	read := func() P {
		v := from.get()
		return *of(&v)
	}
	p := ui.NewSignal(ui.Untrack(read))
	in := control(p).OnChange(func() {
		v := ui.Untrack(from.get)
		*of(&v) = p.Peek()
		from.set(v)
		root.SetChanged()
		// The caller may have refused it.
		p.Set(ui.Untrack(read))
	})
	ui.Watch(read, func(v, _ P) { p.Set(v) })
	return in
}

// textField is a full-width text input.
func textField(value *ui.Signal[string]) ui.Element { return ui.TextInput(value).Style(filled) }

// area is a text area of lo to hi lines.
func area(lo, hi int) func(*ui.Signal[string]) ui.Element {
	return func(value *ui.Signal[string]) ui.Element { return ui.TextArea(value).Lines(lo, hi).Style(filled) }
}

// rows keeps a stable key per row of a list.
type rows[T any] struct {
	list cell[[]T]
	ids  []int
	next int
	keys *ui.Memo[[]int]
}

// rowsOf numbers list's rows, anew after outside changes in length.
func rowsOf[T any](list cell[[]T]) *rows[T] {
	r := &rows[T]{list: list}
	r.keys = ui.NewMemoFunc(func() []int {
		if n := len(list.get()); n != len(r.ids) {
			r.ids = r.ids[:0]
			for range n {
				r.number()
			}
		}
		return slices.Clone(r.ids)
	}, slices.Equal)
	return r
}

func (r *rows[T]) number() {
	r.ids = append(r.ids, r.next)
	r.next++
}

func (r *rows[T]) count() int { return len(r.peek()) }

func (r *rows[T]) peek() []T { return ui.Untrack(r.list.get) }

// add appends v as a new last row.
func (r *rows[T]) add(v T) {
	r.number()
	r.list.set(append(slices.Clip(r.peek()), v))
}

// drop removes the row key.
func (r *rows[T]) drop(key int) {
	i := slices.Index(r.ids, key)
	r.ids = slices.Delete(r.ids, i, i+1)
	r.list.set(slices.Delete(slices.Clone(r.peek()), i, i+1))
}

// each makes a row per key; at and item follow.
func (r *rows[T]) each(row func(key int, at func() int, item cell[T])) {
	ui.For(r.keys.Get, func(key int) int { return key }, func(key int) {
		// A row on its way out keeps what it showed.
		var place int
		var last T
		at := ui.NewMemo(func() int {
			if i := slices.Index(r.keys.Get(), key); i >= 0 {
				place = i
			}
			return place
		})
		item := ui.NewMemoFunc(func() T {
			if i := slices.Index(r.keys.Get(), key); i >= 0 {
				last = r.list.get()[i]
			}
			return last
		}, nil)
		row(key, at.Get, cell[T]{item.Get, func(v T) {
			next := slices.Clone(r.peek())
			next[slices.Index(r.ids, key)] = v
			r.list.set(next)
		}})
	})
}
