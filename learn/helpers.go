// Package learn holds learning and study components.
package learn

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func blank(s string) bool { return strings.TrimSpace(s) == "" }

// str reads text; a nil one is blank.
func str[V ui.StringValue](v V) func() string {
	if kit.IsNil(v) {
		return func() string { return "" }
	}
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	text := reflect.ValueOf(v).String()
	return func() string { return text }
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
	r := reflect.ValueOf(v)
	if r.CanInt() {
		return func() float64 { return float64(r.Int()) }
	}
	return r.Float
}

// whole reads v as int, -1 if out of range.
func whole[V ui.FloatValue](v V) func() int {
	if r := reflect.ValueOf(v); r.CanInt() {
		return func() int { return int(r.Int()) }
	}
	read := num(v)
	return func() int {
		n := math.Floor(read())
		if !(math.Abs(n) <= 1<<53) {
			return -1
		}
		return int(n)
	}
}

// either follows on, giving yes or no.
func either[T any](on func() bool, yes, no T) func() T {
	return func() T {
		if on() {
			return yes
		}
		return no
	}
}

// column lists one text of each item.
func column[T any](items []T, text func(T) string) []string {
	all := make([]string, len(items))
	for i, it := range items {
		all[i] = text(it)
	}
	return all
}

// roster is a checked list whose items have IDs.
type roster[T any] struct {
	all *ui.Memo[[]T]
	id  func(T) string
}

// listed follows read once check passed it.
func listed[T any](name string, read func() []T, id func(T) string, check func([]T)) roster[T] {
	return roster[T]{ui.NewMemoFunc(func() []T {
		all := read()
		check(all)
		kit.Unique(all, id, name)
		return all
	}, nil), id}
}

// index finds id, -1 for none; a binding follows it.
func (l roster[T]) index(id string) int {
	return slices.IndexFunc(l.all.Get(), func(it T) bool { return l.id(it) == id })
}

// find is the item of id, zero if gone.
func (l roster[T]) find(id string) (it T) {
	if i := l.index(id); i >= 0 {
		it = l.all.Get()[i]
	}
	return it
}

// each keeps a row per ID, following its item.
func (l roster[T]) each(row func(id string, item func() T, at func() int)) {
	ui.For(func() []string { return column(l.all.Get(), l.id) }, func(id string) string { return id }, func(id string) {
		// A row on its way out keeps what it showed.
		var last T
		var place int
		row(id, func() T {
			if i := l.index(id); i >= 0 {
				last = l.all.Get()[i]
			}
			return last
		}, func() int {
			if i := l.index(id); i >= 0 {
				place = i
			}
			return place
		})
	})
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if blank(s) || seen[s] {
			panic(fmt.Sprintf("learn: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// grouped returns what groups an integer for the locale.
func grouped() func(n int) string {
	c := ui.Current()
	return func(n int) string {
		return i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
	}
}

// percent rounds done of total; never 100 early, 0 late.
func percent(done, total int) int {
	p := int(math.Round(float64(done) / float64(total) * 100))
	if done < total {
		p = min(p, 99)
	}
	if done > 0 {
		p = max(p, 1)
	}
	return p
}

// countdown is whole seconds left and when they change.
func countdown(now, until time.Time) (secs int64, wake time.Duration) {
	// Unix seconds: Sub saturates past 292 years.
	secs = until.Unix() - now.Unix()
	if until.Nanosecond() > now.Nanosecond() {
		secs++
	}
	wake = time.Duration((until.Nanosecond() - now.Nanosecond() + 1e9) % 1e9)
	if wake == 0 {
		wake = time.Second
	}
	return max(0, secs), wake + time.Millisecond
}

// clock formats seconds as m:ss, or h:mm:ss past an hour.
func clock(secs int64) string {
	if secs >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", secs/3600, secs/60%60, secs%60)
	}
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}
