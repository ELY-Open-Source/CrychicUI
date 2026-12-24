package chat

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// Message is one line of a conversation.
type Message struct {
	// ID stays the same for the life of a message.
	ID           string
	Sender, Text string
	Mine         bool
	At           time.Time
}

func messageID(m Message) string { return m.ID }

// sprintf keeps vet off formats that callers word.
func sprintf(format string, args ...any) string { return fmt.Sprintf(format, args...) }

// def fills an empty string with its default.
func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

// need panics when a component's required value is nil.
func need(component, what string, v any) {
	if kit.IsNil(v) {
		panic(fmt.Sprintf("chat: %s requires non-nil %s", component, what))
	}
}

// size panics on a bad size.
func size(component string, v float32) {
	if !(v >= 0 && v <= math.MaxFloat32) {
		panic(fmt.Sprintf("chat: %s sizes must be finite and not negative", component))
	}
}

// messages panics on one lacking sender, text or time.
func messages(component string, list []Message) {
	for _, m := range list {
		if m.Sender == "" || m.Text == "" || m.At.IsZero() {
			panic(fmt.Sprintf("chat: %s messages need a sender, text and a time", component))
		}
	}
}

// valid follows read; check panics on a bad value.
func valid[T comparable](read func() T, check func(T)) *ui.Memo[T] {
	m := ui.NewMemo(func() T {
		v := read()
		check(v)
		return v
	})
	m.Peek()
	return m
}

// message follows a checked message.
func message(component string, m func() Message) *ui.Memo[Message] {
	need(component, "message", m)
	return valid(m, func(v Message) { messages(component, []Message{v}) })
}

// pick follows on with one of two values.
func pick[T any](on func() bool, yes, no T) func() T {
	return func() T {
		if on() {
			return yes
		}
		return no
	}
}

// clock writes d as m:ss.
func clock(d time.Duration) string {
	s := int64(d / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// dates writes times for the window's language and region.
func dates(o i18n.DateOptions) func(at time.Time) string {
	c := ui.Current()
	return func(at time.Time) string { return i18n.FormatDate(c.Region().Get().FormatLocale(c.Locale()), at, o) }
}

// hours writes times as a short local clock.
func hours() func(at time.Time) string { return dates(i18n.DateOptions{Time: i18n.ShortStyle}) }

// when follows a time as a short local clock.
func when(at time.Time) func() string {
	write := hours()
	return func() string { return write(at) }
}

// filledText follows text; it or a fixed one empty panics.
func filledText[V ui.StringValue](text V, bad string, fixed ...string) *ui.Memo[string] {
	if kit.IsNil(text) || slices.Contains(fixed, "") {
		panic(bad)
	}
	read := func() string { return reflect.ValueOf(text).String() }
	switch x := any(text).(type) {
	case func() string:
		read = x
	case ui.Reader[string]:
		read = x.Get
	}
	return valid(read, func(v string) {
		if v == "" {
			panic(bad)
		}
	})
}
