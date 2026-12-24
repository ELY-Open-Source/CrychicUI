// Package schedule holds calendar components.
package schedule

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Event is one calendar event; Tint picks a color, 0-3.
type Event struct {
	ID, Title, Place string
	Start, End       time.Time
	Tint             int
}

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

// need panics for a nil func, signal or memo.
func need(v any, component, what string) {
	if kit.IsNil(v) {
		panic("schedule: " + component + " requires non-nil " + what)
	}
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func validEvent(component string, event Event) {
	if event.ID == "" || event.Title == "" || !event.End.After(event.Start) || event.Tint < 0 || event.Tint > 3 {
		panic(fmt.Sprintf("schedule: %s has an invalid event %q", component, event.ID))
	}
}

func validEvents(component string, events []Event) {
	seen := map[string]bool{}
	for _, event := range events {
		validEvent(component, event)
		if seen[event.ID] {
			panic(fmt.Sprintf("schedule: %s has a duplicate event %q", component, event.ID))
		}
		seen[event.ID] = true
	}
}

// followEvent checks an event whenever it changes.
func followEvent(component string, event func() Event) *ui.Memo[Event] {
	if event == nil {
		validEvent(component, Event{})
	}
	return ui.NewMemo(func() Event {
		e := event()
		validEvent(component, e)
		return e
	})
}

// followEvents checks a list of events whenever it changes.
func followEvents[V ui.ListValue[Event]](component string, events V) func() []Event {
	need(events, component, "events")
	read := kit.List[Event](events)
	return ui.NewMemoFunc(func() []Event {
		all := read()
		validEvents(component, all)
		return all
	}, nil).Get
}

func eventID(e Event) string { return e.ID }

// byStart is events sorted by their start.
func byStart(events []Event) []Event {
	list := append([]Event(nil), events...)
	sort.SliceStable(list, func(i, j int) bool { return list[i].Start.Before(list[j].Start) })
	return list
}

// eventText is the event's hours on loc's clock.
func eventText(event Event, loc *time.Location) string {
	return event.Start.In(loc).Format("15:04") + "–" + event.End.In(loc).Format("15:04")
}

func sameDate(a, b time.Time) bool {
	a = a.In(b.Location())
	return a.Year() == b.Year() && a.YearDay() == b.YearDay()
}

// inks are the four calendar colors.
var inks = [...]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}

// always is a value that never changes.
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

// whole reads v as int, -1 if out of range.
func whole[V ui.FloatValue](v V) func() int {
	if kit.IsNil(v) {
		return always(-1)
	}
	r := reflect.ValueOf(v)
	if r.CanInt() {
		return always(int(r.Int()))
	}
	read := r.Float
	switch x := any(v).(type) {
	case func() float64:
		read = x
	case ui.Reader[float64]:
		read = x.Get
	}
	return func() int {
		n := math.Floor(read())
		if !(math.Abs(n) <= 1<<53) {
			return -1
		}
		return int(n)
	}
}

// words reads any string value; nil is empty.
func words[V ui.StringValue](v V) func() string {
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

// rows keeps a row per key; item follows its value.
func rows[T any, K comparable](read func() []T, key func(T) K, row func(k K, item func() T)) {
	all := ui.NewMemoFunc(read, nil)
	ui.For(func() []K {
		var keys []K
		for _, it := range all.Get() {
			keys = append(keys, key(it))
		}
		return keys
	}, func(k K) K { return k }, func(k K) {
		var last T
		row(k, ui.NewMemoFunc(func() T {
			for _, it := range all.Get() {
				if key(it) == k {
					last = it
					break
				}
			}
			// A row on its way out keeps what it showed.
			return last
		}, nil).Get)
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

// wave arrives a grid's cells, delayed by line while young.
func wave() func(el ui.Element, line int) ui.Element {
	c := ui.Current()
	born := c.Now()
	return func(el ui.Element, line int) ui.Element {
		var delay time.Duration
		if c.Now().Sub(born) < time.Second {
			delay = time.Duration(min(line, 8)) * 40 * time.Millisecond
		}
		return kit.Arrive(el, kit.From{Y: 4, Fade: 1}, delay)
	}
}

// follows is the time, read again after each wait.
func follows(now func() time.Time, wait func(now time.Time) time.Duration) *ui.Memo[time.Time] {
	c, beat := ui.Current(), ui.NewSignal(0)
	at := ui.NewMemoFunc(func() time.Time {
		beat.Get()
		return now()
	}, nil)
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	ui.WatchFunc(func() time.Duration { return wait(at.Get()) }, func(d, _ time.Duration) {
		stop()
		stop = func() {}
		if d > 0 {
			stop = c.After(d, func() { beat.Set(beat.Peek() + 1) })
		}
	}, nil)
	return at
}

// clock is o, or the window's time if unset.
func clock(o func() time.Time, wait func(now time.Time) time.Duration) func() time.Time {
	c := ui.Current()
	fixed := func() bool { return o != nil && !o().IsZero() }
	return follows(func() time.Time {
		if fixed() {
			return o()
		}
		return c.Now()
	}, func(now time.Time) time.Duration {
		if fixed() {
			return 0
		}
		return wait(now)
	}).Get
}

func nextMinute(now time.Time) time.Duration {
	return now.Truncate(time.Minute).Add(time.Minute).Sub(now)
}

func nextDay(now time.Time) time.Duration {
	return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location()).Sub(now)
}

// span clips an event to day's local midnight bounds.
func span(event Event, day time.Time) (from, to time.Time, ok bool) {
	lo := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	hi := lo.AddDate(0, 0, 1)
	from, to = event.Start, event.End
	if from.Before(lo) {
		from = lo
	}
	if to.After(hi) {
		to = hi
	}
	return from, to, from.Before(to)
}

// hours is v's clock hour on day; 24 past it.
func hours(v, day time.Time) float32 {
	if !sameDate(v, day) {
		return 24
	}
	l := v.In(day.Location())
	return float32(l.Hour()) + float32(l.Minute())/60 + float32(l.Second())/3600
}

// lanes packs events by clock hour; least is a minimum.
func lanes(events []Event, day time.Time, least float32) [][]Event {
	type placed struct {
		e        Event
		top, end float32
	}
	var list []placed
	for _, e := range events {
		if from, to, ok := span(e, day); ok {
			top := hours(from, day)
			list = append(list, placed{e, top, max(hours(to, day), top+least)})
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].top < list[j].top })
	var out [][]Event
	var ends []float32
	for _, p := range list {
		free := -1
		for i, end := range ends {
			if end <= p.top {
				free = i
				break
			}
		}
		if free < 0 {
			out, ends = append(out, nil), append(ends, 0)
			free = len(out) - 1
		}
		out[free], ends[free] = append(out[free], p.e), p.end
	}
	return out
}

// lanesOf lists the events that touch day.
func lanesOf(events []Event, day time.Time) []Event {
	var out []Event
	for _, lane := range lanes(events, day, 0) {
		out = append(out, lane...)
	}
	return out
}

// instant keys a time over its whole range.
func instant(v time.Time) [2]int64 { return [2]int64{v.Unix(), int64(v.Nanosecond())} }

// glyph is a square Lucide icon in the text color.
func glyph[V ui.StringValue](name V, size float32) ui.Element {
	look := s.Of(s.Size(size), kept)
	if read, ok := any(name).(func() string); ok {
		return ui.Icon(func() *ui.SVG { return icon.Must(read()) }).Style(look)
	}
	return ui.Icon(icon.Must(reflect.ValueOf(name).String())).Style(look)
}
