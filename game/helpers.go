// Package game holds game interface components.
package game

import (
	"fmt"
	"math"
	"math/rand/v2"
	"reflect"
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

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func always[T any](v T) func() T { return func() T { return v } }

// either follows on with one of two values.
func either[T any](on func() bool, yes, no T) func() T {
	return func() T {
		if on() {
			return yes
		}
		return no
	}
}

// words reads any text value; nil if it is nil.
func words[V ui.StringValue](v V) func() string {
	if kit.IsNil(v) {
		return nil
	}
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	return always(reflect.ValueOf(v).String())
}

// whole reads v as int; bad values become math.MinInt.
func whole[V ui.FloatValue](v V) func() int {
	if kit.IsNil(v) {
		return always(math.MinInt)
	}
	var read func() float64
	switch x := any(v).(type) {
	case func() float64:
		read = x
	case ui.Reader[float64]:
		read = x.Get
	default:
		r := reflect.ValueOf(v)
		if r.CanInt() {
			return always(int(r.Int()))
		}
		read = r.Float
	}
	return func() int {
		n := math.Floor(read())
		if !(math.Abs(n) <= 1<<53) {
			return math.MinInt
		}
		return int(n)
	}
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("game: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

func names[T any](list []T, of func(T) string) []string {
	out := make([]string, len(list))
	for i, it := range list {
		out[i] = of(it)
	}
	return out
}

// checked follows read's list; check and twin IDs panic.
func checked[T any](read func() []T, id func(T) string, name string, check func([]T)) *ui.Memo[[]T] {
	return ui.NewMemoFunc(func() []T {
		all := read()
		check(all)
		kit.Unique(all, id, name)
		return all
	}, nil)
}

// rows keeps a row per ID that follows its item.
func rows[T any](read func() []T, id func(T) string, row func(id string, at func() int, item func() T)) {
	type spot struct {
		at   int
		item T
	}
	byID := ui.NewMemoFunc(func() map[string]spot {
		all := map[string]spot{}
		for i, it := range read() {
			all[id(it)] = spot{i, it}
		}
		return all
	}, nil)
	ui.For(func() []string { return names(read(), id) }, same, func(k string) {
		var last spot
		// A row on its way out keeps what it showed.
		now := func() spot {
			if it, ok := byID.Get()[k]; ok {
				last = it
			}
			return last
		}
		row(k, func() int { return now().at }, func() T { return now().item })
	})
}

func same[K comparable](k K) K { return k }

// places makes a row per place, lo up to hi.
func places(lo, hi func() int, row func(i int)) {
	ui.For(func() []int {
		var all []int
		for i := lo(); i < hi(); i++ {
			all = append(all, i)
		}
		return all
	}, same, row)
}

// grouped returns what groups an integer for the locale.
func grouped() func(n any) string {
	c := ui.Current()
	return func(n any) string {
		return i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
	}
}

// chance picks at random, seeded by the window's clock.
func chance() func(n int) int {
	return rand.New(rand.NewPCG(uint64(ui.Current().Now().UnixNano()), 1)).IntN
}

// timer runs one func later; a new one replaces it.
func timer() func(d time.Duration, fn func()) {
	c, stop := ui.Current(), func() {}
	ui.OnCleanup(func() { stop() })
	return func(d time.Duration, fn func()) {
		stop()
		stop = c.After(d, fn)
	}
}

// ellipse is a closed ellipse path.
func ellipse(cx, cy, rx, ry float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-ry)
	p.CubeTo(cx+rx*k, cy-ry, cx+rx, cy-ry*k, cx+rx, cy)
	p.CubeTo(cx+rx, cy+ry*k, cx+rx*k, cy+ry, cx, cy+ry)
	p.CubeTo(cx-rx*k, cy+ry, cx-rx, cy+ry*k, cx-rx, cy)
	p.CubeTo(cx-rx, cy-ry*k, cx-rx*k, cy-ry, cx, cy-ry)
	return p.Close()
}

// ring is a circle path starting at the top, clockwise.
func ring(cx, cy, r float32) *ui.Path { return ellipse(cx, cy, r, r) }

// heart is a filled heart path inside r.
func heart(r ui.Rect) *ui.Path {
	var p ui.Path
	x, y, w, h := r.X, r.Y, r.W, r.H
	p.MoveTo(x+w/2, y+h*0.92)
	p.CubeTo(x+w*0.1, y+h*0.62, x-w*0.02, y+h*0.3, x+w*0.2, y+h*0.12)
	p.CubeTo(x+w*0.36, y, x+w*0.48, y+h*0.08, x+w/2, y+h*0.22)
	p.CubeTo(x+w*0.52, y+h*0.08, x+w*0.64, y, x+w*0.8, y+h*0.12)
	p.CubeTo(x+w*1.02, y+h*0.3, x+w*0.9, y+h*0.62, x+w/2, y+h*0.92)
	return p.Close()
}

// wedge is a pie slice, radians clockwise from the top.
func wedge(cx, cy, r float32, a, b float64) *ui.Path {
	var p ui.Path
	p.MoveTo(cx, cy)
	steps := max(2, int(math.Ceil((b-a)/(math.Pi/24))))
	for i := 0; i <= steps; i++ {
		th := a + (b-a)*float64(i)/float64(steps)
		p.LineTo(cx+r*float32(math.Sin(th)), cy-r*float32(math.Cos(th)))
	}
	return p.Close()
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

// star is a filled five-point star inside r.
func star(r ui.Rect) *ui.Path {
	var p ui.Path
	cx, cy := r.X+r.W/2, r.Y+r.H*0.54
	outer, inner := min(r.W, r.H)/2, min(r.W, r.H)/5
	for i := range 10 {
		rad := outer
		if i%2 == 1 {
			rad = inner
		}
		th := float64(i) * math.Pi / 5
		x, y := cx+rad*float32(math.Sin(th)), cy-rad*float32(math.Cos(th))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return p.Close()
}
