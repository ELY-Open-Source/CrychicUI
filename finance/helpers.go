// Package finance holds money and market components.
package finance

import (
	"fmt"
	"math"
	"reflect"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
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

// num reads v; nil is NaN, outside every range.
func num[V ui.FloatValue](v V) func() float64 {
	if kit.IsNil(v) {
		return math.NaN
	}
	switch x := any(v).(type) {
	case func() float64:
		return x
	case ui.Reader[float64]:
		return x.Get
	}
	return always(reflect.ValueOf(v).Convert(reflect.TypeFor[float64]()).Float())
}

// whole reads v; nil is below every range.
func whole[V s.IntValue](v V) func() int {
	if kit.IsNil(v) {
		return always(math.MinInt)
	}
	switch x := any(v).(type) {
	case func() int:
		return x
	case ui.Reader[int]:
		return x.Get
	}
	return always(int(reflect.ValueOf(v).Int()))
}

// checked follows read, which panics on bad data, here first.
func checked[T any](read func() T) *ui.Memo[T] {
	m := ui.NewMemoFunc(read, nil)
	m.Peek()
	return m
}

// repaint paints e again as what get reads changes.
func repaint[T any](e ui.Element, get func() T) {
	ui.Effect(func() {
		get()
		e.Repaint()
	})
}

// drawIn goes from 0 to 1 once.
func drawIn(d time.Duration) *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{}, {At: d, Value: 1, Ease: ui.EaseOut}})
}

// roster is a checked list whose rows go by ID.
type roster[T any] struct {
	all   *ui.Memo[[]T]
	id    func(T) string
	place *ui.Memo[map[string]int]
}

// listed checks items whenever they change; name labels twins.
func listed[T any, V ui.ListValue[T]](items V, id func(T) string, name string, check func([]T)) roster[T] {
	read := kit.List[T](items)
	if read == nil {
		read = always([]T(nil))
	}
	all := checked(func() []T {
		list := read()
		check(list)
		kit.Unique(list, id, name)
		return list
	})
	return roster[T]{all, id, ui.NewMemoFunc(func() map[string]int {
		at := map[string]int{}
		for i, it := range all.Get() {
			at[id(it)] = i
		}
		return at
	}, nil)}
}

func (r roster[T]) count() int { return len(r.all.Get()) }

// has reports whether an item has the ID.
func (r roster[T]) has(id string) bool {
	_, ok := r.place.Get()[id]
	return ok
}

// index is where the item stands, -1 for none.
func (r roster[T]) index(id string) int {
	if i, ok := r.place.Get()[id]; ok {
		return i
	}
	return -1
}

// sum adds up what of gives for each item.
func (r roster[T]) sum(of func(T) float64) float64 {
	total := 0.0
	for _, it := range r.all.Get() {
		total += of(it)
	}
	return total
}

// follow returns an ID's item and place, following both.
func (r roster[T]) follow(id string) (item func() T, at func() int) {
	var last T
	var spot int
	// A row on its way out keeps what it showed.
	find := func() {
		if i, ok := r.place.Get()[id]; ok {
			last, spot = r.all.Get()[i], i
		}
	}
	return func() T { find(); return last }, func() int { find(); return spot }
}

// each keeps a row per ID.
func (r roster[T]) each(row func(id string, item func() T, at func() int)) {
	ui.For(func() []string {
		all := r.all.Get()
		ids := make([]string, len(all))
		for i, it := range all {
			ids[i] = r.id(it)
		}
		return ids
	}, func(id string) string { return id }, func(id string) {
		item, at := r.follow(id)
		row(id, item, at)
	})
}

// notLast follows whether a row has one below it.
func (r roster[T]) notLast(at func() int) func() bool {
	return func() bool { return at() < r.count()-1 }
}

// twins finds a text that an earlier item has too.
func twins[T any](list []T, i int, of func(T) string) bool {
	for _, it := range list[:i] {
		if of(it) == of(list[i]) {
			return true
		}
	}
	return false
}

// moneyText returns what formats amounts for the locale.
func moneyText(currency string) func(value float64) string {
	c := ui.Current()
	return func(value float64) string {
		if currency == "" || !finite(value) {
			panic("finance: invalid money")
		}
		o := i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2}
		return currency + " " + i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), value, o)
	}
}

// changeInk is green for gains, red for losses, else muted.
func changeInk(change float64) s.Color {
	switch {
	case change > 0:
		return s.Palette.Success
	case change < 0:
		return s.Palette.Danger
	}
	return s.Palette.TextMuted
}

// mixed resolves the theme's from and to, k toward to.
func mixed(t *ui.Theme, from, to s.Color, k float32) s.Color {
	return t.Resolve(from).Mix(t.Resolve(to), k)
}

// blend follows the theme's mix of two colors.
func blend(from, to s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color { return mixed(c.Theme(), from, to, k) }
}

// palette is the i-th category color from the theme.
func palette(t *ui.Theme, i int) s.Color {
	switch (i%6 + 6) % 6 {
	case 0:
		return t.Resolve(t.Accent)
	case 1:
		return t.Resolve(t.Success)
	case 2:
		return t.Resolve(t.Warning)
	case 3:
		return t.Resolve(t.Danger)
	case 4:
		return mixed(t, t.Accent, t.Success, 0.5)
	}
	return mixed(t, t.Warning, t.Danger, 0.5)
}

// hue follows the category color of a place.
func hue(at func() int) func() s.Color {
	c := ui.Current()
	return func() s.Color { return palette(c.Theme(), at()) }
}

// badMoney is the panic text for an unshowable amount.
func badMoney(value float64) string { return fmt.Sprintf("finance: invalid money %v", value) }
