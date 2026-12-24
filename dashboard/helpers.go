// Package dashboard holds analytics components.
package dashboard

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Point is one value in a series.
type Point struct {
	Label string
	Value float64
}

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// always is a value that never changes.
func always[T any](v T) func() T { return func() T { return v } }

// optional reads an option; nil is the zero value.
func optional[T any](read func() T) func() T {
	if read == nil {
		var zero T
		return always(zero)
	}
	return read
}

// text reads any text value; nil is empty.
func text[V ui.StringValue](v V) func() string {
	if kit.IsNil(v) {
		return always("")
	}
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	return always(reflect.ValueOf(v).String())
}

// num reads any number; nil is NaN, outside every range.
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
	r := reflect.ValueOf(v)
	if r.CanInt() {
		return always(float64(r.Int()))
	}
	return always(r.Float())
}

// whole reads a count, exact for ints; none is -1.
func whole[V ui.FloatValue](v V) func() int {
	if r := reflect.ValueOf(v); r.CanInt() {
		return always(int(r.Int()))
	}
	read := num(v)
	return func() int {
		n := math.Floor(read())
		if !(n >= 0 && n < math.MaxInt) {
			return -1
		}
		return int(n)
	}
}

// items reads any list value; nil is an empty list.
func items[T any, V ui.ListValue[T]](list V) func() []T { return optional(kit.List[T](list)) }

// unique panics unless names are set and distinct.
func unique(component string, names []string) {
	seen := make(map[string]bool, len(names))
	for _, n := range names {
		if n == "" || seen[n] {
			panic(fmt.Sprintf("dashboard: %s name %q must be unique and not empty", component, n))
		}
		seen[n] = true
	}
}

func column[T any](list []T, of func(T) string) []string {
	out := make([]string, len(list))
	for i, it := range list {
		out[i] = of(it)
	}
	return out
}

// rows is a checked list whose rows go by ID.
type rows[T any] struct {
	all *ui.Memo[[]T]
	id  func(T) string
}

// listed checks read's list whenever it changes; name labels twins.
func listed[T any](read func() []T, id func(T) string, name string, check func([]T)) rows[T] {
	return rows[T]{ui.NewMemoFunc(func() []T {
		list := read()
		check(list)
		kit.Unique(list, id, name)
		return list
	}, nil), id}
}

// at is the place of an ID, or -1.
func (r rows[T]) at(id string) int {
	return slices.IndexFunc(r.all.Get(), func(it T) bool { return r.id(it) == id })
}

func (r rows[T]) empty() bool { return len(r.all.Get()) == 0 }

func (r rows[T]) last() int { return len(r.all.Get()) - 1 }

// each keeps a row per ID; both funcs follow it.
func (r rows[T]) each(row func(id string, item func() T, place func() int)) {
	ui.For(func() []string { return column(r.all.Get(), r.id) }, func(id string) string { return id }, func(id string) {
		// A row on its way out keeps what it showed.
		type spot struct {
			item  T
			place int
		}
		var last spot
		now := ui.NewMemoFunc(func() spot {
			if i := r.at(id); i >= 0 {
				last = spot{r.all.Get()[i], i}
			}
			return last
		}, nil)
		row(id, func() T { return now.Get().item }, func() int { return now.Get().place })
	})
}

// places makes a row for each place below n.
func places(n func() int, row func(i int)) {
	ui.For(func() []int {
		all := make([]int, n())
		for i := range all {
			all[i] = i
		}
		return all
	}, func(i int) int { return i }, row)
}

// numbers returns what groups a number for the locale.
func numbers() func(v any) string {
	c := ui.Current()
	return func(v any) string {
		return i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), v, i18n.NumberOptions{Integer: true})
	}
}

// moneyText returns what writes an amount as typography.Money does.
func moneyText(currency string) func(v float64) string {
	c := ui.Current()
	return func(v float64) string {
		return currency + " " + i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), v,
			i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2})
	}
}

// percent writes a share of one, without decimals.
func percent(share float64) string { return fmt.Sprintf("%.0f%%", 100*share) }

// falling reports a change written with a minus sign.
func falling(text string) bool { return strings.HasPrefix(text, "-") || strings.HasPrefix(text, "−") }

// mixed resolves the theme's from and to, k toward to.
func mixed(t *ui.Theme, from, to s.Color, k float32) s.Color {
	return t.Resolve(from).Mix(t.Resolve(to), k)
}

// palette is the i-th category color of the theme.
func palette(t *ui.Theme, i int) s.Color {
	inks := [...]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	switch i %= len(inks) + 2; i {
	case 4:
		return mixed(t, s.Palette.Accent, s.Palette.Success, 0.5)
	case 5:
		return mixed(t, s.Palette.Warning, s.Palette.Danger, 0.5)
	}
	return inks[i]
}

// paletteOf follows the category color of a place.
func paletteOf(place func() int) func() s.Color {
	c := ui.Current()
	return func() s.Color { return palette(c.Theme(), place()) }
}

// either follows on with one of two values.
func either[T any](on func() bool, yes, no T) func() T {
	return func() T {
		if on() {
			return yes
		}
		return no
	}
}

// statusInk colors a health state.
func statusInk(state Status) s.Color {
	return [...]s.Color{s.Palette.Success, s.Palette.Warning, s.Palette.Danger}[state]
}

// statusGlyph is a health state's icon.
func statusGlyph(state Status) string {
	return [...]string{"circle-check", "triangle-alert", "circle-x"}[state]
}
