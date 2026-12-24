package motion

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberTickerOptions tune a NumberTicker.
type NumberTickerOptions struct {
	// From is where the first count starts.
	From float64
	// Format writes the number; "%.0f" when empty.
	Format string
}

var count = []ui.Keyframe{{Value: 0}, {At: 800 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}

// leg is one count from a number to the next.
type leg struct{ from, to float64 }

// at is the number k of the way along.
func (l leg) at(k float32) float64 {
	if k >= 1 {
		return l.to
	}
	return l.from + (l.to-l.from)*float64(k)
}

// NumberTicker counts to value with easing, from where it shows.
func NumberTicker[V ui.FloatValue](value V, o NumberTickerOptions) ui.Element {
	goal := ui.NewMemo(number("NumberTicker", value))
	finite("NumberTicker", o.From)
	if o.Format == "" {
		o.Format = "%.0f"
	}
	way, on := ui.NewAnimated(1, ui.Animation{}), ui.NewSignal(leg{o.From, o.From})
	ui.Watch(goal.Get, func(to, _ float64) {
		from := on.Peek().at(way.Peek())
		on.Set(leg{from, to})
		if from != to {
			way.Jump(0)
			way.Play(count)
		}
	})
	return ui.Box().Children(func() {
		ui.Text(func() string { return fmt.Sprintf(o.Format, on.Get().at(way.Get())) }).
			Label(func() string { return fmt.Sprintf(o.Format, goal.Get()) }).Style(s.FontFeatures("tnum"))
	})
}
