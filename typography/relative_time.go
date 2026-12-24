package typography

import (
	"cmp"
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

// RelativeTimeOptions override the English relative-time copy, read once.
type RelativeTimeOptions struct {
	Now, Minute, Hour, Day string
	AgoSuffix, InPrefix    string
}

// RelativeTime is relative text updating with the clock.
func RelativeTime(when func() time.Time, o RelativeTimeOptions) ui.Element {
	need("RelativeTime", "", "when", when)
	o = RelativeTimeOptions{
		Now: cmp.Or(o.Now, "now"), Minute: cmp.Or(o.Minute, "min"), Hour: cmp.Or(o.Hour, "hr"), Day: cmp.Or(o.Day, "d"),
		AgoSuffix: cmp.Or(o.AgoSuffix, " ago"), InPrefix: cmp.Or(o.InPrefix, "in "),
	}
	c, tick := ui.Current(), ui.NewSignal(0)
	// Text and timer share one look at the clock.
	now := ui.NewMemoFunc(func() wording {
		tick.Get()
		return relative(c.Now().Sub(when()), o)
	}, nil)
	cancel := func() {}
	ui.OnCleanup(func() { cancel() })
	ui.Effect(func() {
		next := now.Get().next
		cancel()
		cancel = c.After(next, func() { tick.Set(tick.Peek() + 1) })
	})
	return crossFade(ui.Text(func() string { return now.Get().text }))
}

// wording is a text and how long it holds.
type wording struct {
	text string
	next time.Duration
}

// relative words an age and tells when that changes.
func relative(age time.Duration, o RelativeTimeOptions) wording {
	d, future := age.Abs(), age < 0
	unit, name := time.Minute, o.Minute
	switch {
	case d < time.Minute && future:
		return wording{o.Now, d + time.Minute}
	case d < time.Minute:
		return wording{o.Now, time.Minute - d}
	case d >= 24*time.Hour:
		unit, name = 24*time.Hour, o.Day
	case d >= time.Hour:
		unit, name = time.Hour, o.Hour
	}
	text := fmt.Sprintf("%d %s", d/unit, name)
	if future {
		return wording{o.InPrefix + text, d%unit + time.Millisecond}
	}
	return wording{text + o.AgoSuffix, unit - d%unit}
}
