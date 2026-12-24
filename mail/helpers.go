// Package mail holds mail and communication components.
package mail

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// Mail is one message summary and body; Attached marks files.
type Mail struct {
	ID, Sender, Subject, Preview, Body, Time string
	Unread, Attached                         bool
}

// Contact is a person; Phone and Role are optional.
type Contact struct {
	ID, Name, Email, Phone, Role string
}

// Participant is one call participant.
type Participant struct {
	ID, Name        string
	Muted, Speaking bool
}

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

// pick follows on with one of two values.
func pick[T any](on func() bool, yes, no T) func() T {
	return func() T {
		if on() {
			return yes
		}
		return no
	}
}

func always[T any](v T) func() T { return func() T { return v } }

// need panics for a nil func, signal or memo.
func need(v any, component, what string) {
	if kit.IsNil(v) {
		panic("mail: " + component + " requires non-nil " + what)
	}
}

func validMail(component string, m Mail) {
	if m.ID == "" || m.Sender == "" || m.Subject == "" || m.Time == "" {
		panic(fmt.Sprintf("mail: %s message %q needs id, sender, subject, and time", component, m.ID))
	}
}

func validContact(component string, p Contact) {
	if p.ID == "" || p.Name == "" || p.Email == "" {
		panic(fmt.Sprintf("mail: %s contact %q needs id, name, and email", component, p.ID))
	}
}

// unique panics when names repeat or are empty.
func unique(component string, names []string) {
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || seen[name] {
			panic(fmt.Sprintf("mail: %s has an empty or repeated %q", component, name))
		}
		seen[name] = true
	}
}

func column[T any](list []T, of func(T) string) []string {
	out := make([]string, len(list))
	for i, it := range list {
		out[i] = of(it)
	}
	return out
}

func mailID(m Mail) string               { return m.ID }
func participantID(p Participant) string { return p.ID }
func same(id string) string              { return id }

// rows is a checked list whose rows go by ID.
type rows[T comparable] struct {
	all *ui.Memo[[]T]
	id  func(T) string
}

// listed checks read's list whenever it changes.
func listed[T comparable](read func() []T, id func(T) string, check func([]T)) rows[T] {
	return rows[T]{ui.NewMemoFunc(func() []T {
		list := read()
		check(list)
		return list
	}, nil), id}
}

func (r rows[T]) empty() bool { return len(r.all.Get()) == 0 }

func (r rows[T]) count() string { return fmt.Sprint(len(r.all.Get())) }

// last reports whether id ends the list.
func (r rows[T]) last(id string) bool {
	all := r.all.Get()
	return len(all) > 0 && r.id(all[len(all)-1]) == id
}

// index is where id is now, for handlers.
func (r rows[T]) index(id string) int {
	return slices.IndexFunc(r.all.Peek(), func(it T) bool { return r.id(it) == id })
}

// follow reads the item with an ID, even once gone.
func (r rows[T]) follow(id string) func() T {
	var last T
	return ui.NewMemo(func() T {
		for _, it := range r.all.Get() {
			if r.id(it) == id {
				last = it
			}
		}
		return last
	}).Get
}

// each keeps a row per ID; item follows the list.
func (r rows[T]) each(row func(id string, item func() T)) {
	ui.For(func() []string { return column(r.all.Get(), r.id) }, same, func(id string) { row(id, r.follow(id)) })
}

// part edits one field of whole; save writes it back.
func part[T, V comparable](whole *ui.Signal[T], at func(*T) *V) (own *ui.Signal[V], save func(tell func())) {
	read := func(v T) V { return *at(&v) }
	own = ui.NewSignal(read(whole.Peek()))
	ui.Watch(func() V { return read(whole.Get()) }, func(v, _ V) { own.Set(v) })
	return own, func(tell func()) {
		v := whole.Peek()
		*at(&v) = own.Peek()
		whole.Set(v)
		tell()
		// The caller may have refused the edit.
		own.Set(read(whole.Peek()))
	}
}

// choose selects id as root's user edit; cue Select.
func choose(root ui.Element, selected *ui.Signal[string], id string, log func()) func() {
	return func() {
		if selected.Peek() == id {
			return
		}
		selected.Set(id)
		root.SetChanged()
		sound.Play(sound.Select)
		log()
	}
}

// spin runs 0 to 1 each period; zero rests.
func spin(period func() time.Duration, ease ui.Easing) *ui.Animated {
	turn := ui.NewAnimated(0, ui.Animation{})
	ui.Watch(period, func(d, _ time.Duration) {
		if d == 0 {
			turn.Jump(0)
			return
		}
		turn.Play([]ui.Keyframe{{}, {At: d, Value: 1, Ease: ease}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
	})
	return turn
}

// repaint paints e again as what get reads changes.
func repaint[T any](e ui.Element, get func() T) {
	ui.Effect(func() {
		get()
		e.Repaint()
	})
}

// hourly is the time, read again each local hour.
func hourly() *ui.Signal[time.Time] {
	c := ui.Current()
	now, stop := ui.NewSignal(c.Now()), func() {}
	var arm func()
	arm = func() {
		at := now.Peek()
		stop = c.After(time.Hour-intoHour(at), func() {
			now.Set(c.Now())
			arm()
		})
	}
	arm()
	ui.OnCleanup(func() { stop() })
	return now
}

// intoHour is how far t is past its local hour.
func intoHour(t time.Time) time.Duration {
	return time.Duration(t.Minute())*time.Minute + time.Duration(t.Second())*time.Second + time.Duration(t.Nanosecond())
}

func bytes(n int64) string {
	if n < 0 {
		panic("mail: attachment size must not be negative")
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	value := float64(n)
	for _, suffix := range []string{"KB", "MB", "GB", "TB"} {
		value /= unit
		if value < unit {
			return fmt.Sprintf("%.1f %s", value, suffix)
		}
	}
	return fmt.Sprintf("%.1f PB", value/unit)
}
