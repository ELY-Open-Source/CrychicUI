// Package devtools holds developer and operations components.
package devtools

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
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

// part is n of total, or zero of nothing.
func part(n, total float64) float64 {
	if total <= 0 {
		return 0
	}
	return n / total
}

// checked follows read; a bad first value panics here.
func checked[T any](read func() T) *ui.Memo[T] {
	m := ui.NewMemoFunc(read, nil)
	m.Peek()
	return m
}

// orZero reads v, the zero value for a nil func.
func orZero[T any](v func() T) func() T {
	if v == nil {
		return func() (zero T) { return zero }
	}
	return v
}

// orBad reads v, -1 for a nil func.
func orBad[T ~int | ~int64](v func() T) func() T {
	if v == nil {
		return func() T { return -1 }
	}
	return v
}

// listed reads any list value; a nil one is empty.
func listed[T any, V ui.ListValue[T]](list V) func() []T {
	if read := kit.List[T](list); read != nil {
		return read
	}
	return func() []T { return nil }
}

// words reads any text value; a nil one is empty.
func words[V ui.StringValue](v V) func() string {
	if kit.IsNil(v) {
		return func() string { return "" }
	}
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	fixed := reflect.ValueOf(v).String()
	return func() string { return fixed }
}

// num reads any number value; a nil one is NaN.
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
	n := reflect.ValueOf(v).Convert(reflect.TypeFor[float64]()).Float()
	return func() float64 { return n }
}

// rows keeps a row per key; item follows its value.
func rows[T any, K comparable](read func() []T, key func(T) K, row func(k K, item func() T)) {
	byKey := ui.NewMemoFunc(func() map[K]T {
		all := map[K]T{}
		for _, it := range read() {
			all[key(it)] = it
		}
		return all
	}, nil)
	ui.For(func() []K {
		var keys []K
		for _, it := range read() {
			keys = append(keys, key(it))
		}
		return keys
	}, func(k K) K { return k }, func(k K) {
		var last T
		row(k, func() T {
			// A row on its way out keeps what it showed.
			if it, ok := byKey.Get()[k]; ok {
				last = it
			}
			return last
		})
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

// nth is vs[i], or zero for a leaving row.
func nth[T any](vs []T, i int) (v T) {
	if i >= 0 && i < len(vs) {
		v = vs[i]
	}
	return v
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("devtools: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// column takes one text of each item.
func column[T any](list []T, of func(T) string) []string {
	out := make([]string, len(list))
	for i, it := range list {
		out[i] = of(it)
	}
	return out
}

// Stage is a deploy environment.
type Stage int

const (
	StageDevelopment Stage = iota
	StagePreview
	StageStaging
	StageProduction
)

func stageInk(v Stage) s.Color {
	return [...]s.Color{s.Palette.Success, s.Palette.Accent, s.Palette.Warning, s.Palette.Danger}[v]
}

func validStage(component string, s Stage) {
	if s < StageDevelopment || s > StageProduction {
		panic(fmt.Sprintf("devtools: %s stage %d is not Development to Production", component, s))
	}
}

// StepState is where a pipeline step stands.
type StepState int

const (
	StepPending StepState = iota
	StepRunning
	StepDone
	StepFailed
)

// HealthState is how a service or endpoint is doing.
type HealthState int

const (
	HealthUp HealthState = iota
	HealthDegraded
	HealthDown
)

func healthInk(h HealthState) s.Color {
	return [...]s.Color{s.Palette.Success, s.Palette.Warning, s.Palette.Danger}[h]
}

func validHealth(component, label string, h HealthState) {
	if h < HealthUp || h > HealthDown {
		panic(fmt.Sprintf("devtools: %s %q state %d is not Up to Down", component, label, h))
	}
}

// Level is a log level.
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// levelInk colors a level.
func levelInk(l Level) s.Color {
	return [...]s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Warning, s.Palette.Danger}[l]
}

func validLevel(component string, l Level) {
	if l < LevelDebug || l > LevelError {
		panic(fmt.Sprintf("devtools: %s level %d is not Debug to Error", component, l))
	}
}

// statusInk colors an HTTP status.
func statusInk(code int) s.Color {
	switch {
	case code >= 500:
		return s.Palette.Danger
	case code >= 400:
		return s.Palette.Warning
	case code >= 300:
		return s.Palette.Accent
	}
	return s.Palette.Success
}

// methodInk colors an HTTP method.
func methodInk(method string) s.Color {
	switch method {
	case "GET":
		return s.Palette.Accent
	case "POST":
		return s.Palette.Success
	case "DELETE":
		return s.Palette.Danger
	}
	return s.Palette.Warning
}

// loadInk warns from 0.7 and alarms from 0.9.
func loadInk(v float64) s.Color {
	switch {
	case v >= 0.9:
		return s.Palette.Danger
	case v >= 0.7:
		return s.Palette.Warning
	}
	return s.Palette.Accent
}

// took formats a duration as ms or s.
func took(d time.Duration) string {
	if d < time.Second {
		return strconv.FormatFloat(math.Round(float64(d)/float64(time.Millisecond)*10)/10, 'f', -1, 64) + " ms"
	}
	return strconv.FormatFloat(math.Round(d.Seconds()*100)/100, 'f', -1, 64) + " s"
}

// numbers returns what groups an integer for the locale.
func numbers() func(n int64) string {
	c := ui.Current()
	return func(n int64) string {
		return i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
	}
}

// remaining is whole seconds left and when they change.
func remaining(now, until time.Time) (secs int64, wake time.Duration) {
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

// countdown follows the whole seconds left; it wakes each second.
func countdown(until func() time.Time) *ui.Signal[int64] {
	c, at, stop := ui.Current(), ui.NewMemo(until), func() {}
	first, _ := remaining(c.Now(), at.Peek())
	left := ui.NewSignal(first)
	ui.OnCleanup(func() { stop() })
	var count func()
	count = func() {
		stop()
		secs, wake := remaining(c.Now(), at.Peek())
		left.Set(secs)
		if secs > 0 {
			stop = c.After(wake, count)
		}
	}
	ui.Watch(at.Get, func(_, _ time.Time) { count() })
	return left
}

// span formats seconds as its two largest units.
func span(secs int64) string {
	switch {
	case secs >= 86400:
		return fmt.Sprintf("%dd %dh", secs/86400, secs/3600%24)
	case secs >= 3600:
		return fmt.Sprintf("%dh %dm", secs/3600, secs/60%60)
	case secs >= 60:
		return fmt.Sprintf("%dm %ds", secs/60, secs%60)
	}
	return fmt.Sprintf("%ds", secs)
}

// bounds is the least and greatest of values.
func bounds(component string, values []float64) (lo, hi float64) {
	if len(values) == 0 {
		panic(fmt.Sprintf("devtools: %s needs values", component))
	}
	lo, hi = values[0], values[0]
	for _, v := range values {
		if !finite(v) {
			panic(fmt.Sprintf("devtools: %s value %v is not finite", component, v))
		}
		lo, hi = min(lo, v), max(hi, v)
	}
	if !finite(hi - lo) {
		panic(fmt.Sprintf("devtools: %s range overflows", component))
	}
	return lo, hi
}

// place finds the item with key k, or -1.
func place[T any, K comparable](read func() []T, key func(T) K, k K) func() int {
	return func() int { return slices.IndexFunc(read(), func(it T) bool { return key(it) == k }) }
}
