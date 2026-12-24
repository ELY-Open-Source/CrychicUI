package datetime

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StopwatchOptions tune a Stopwatch.
type StopwatchOptions struct {
	// Button copy; Lap formats the lap number in.
	Start, Stop, Lap, Reset string
}

// lap is one round, counted from 1.
type lap struct {
	n     int
	split time.Duration
}

// Stopwatch counts up with start, lap and reset.
func Stopwatch(o StopwatchOptions) ui.Element {
	def(&o.Start, "Start")
	def(&o.Stop, "Stop")
	def(&o.Lap, "Lap %d")
	def(&o.Reset, "Reset")
	c, running, elapsed := ui.Current(), ui.NewSignal(false), ui.NewSignal(time.Duration(0))
	// The newest lap comes first.
	laps := ui.NewSignalFunc[[]lap](nil, nil)
	var from time.Time
	var banked, lapped time.Duration
	read := func(now time.Time) { elapsed.Set(banked + now.Sub(from)) }
	loop := ui.OnFrame(func(f ui.Frame) bool {
		if running.Peek() {
			read(f.Now)
		}
		return running.Peek()
	})
	root := ui.Column().BaseStyle(s.Gap(12), s.MinWidth(256)).Style(start)
	done := func(event string, args ...any) {
		sound.Play(sound.Tick)
		root.SetChanged()
		kit.Log("Stopwatch", event, args...)
	}
	return root.Children(func() {
		kit.Numeric(func() string { return stopwatch(elapsed.Get()) }).Style(s.FontSize(kit.Rem(2.25)), s.FontWeight(600))
		ui.Row().BaseStyle(side, s.Gap(8)).Children(func() {
			toggle := act(func() string {
				if running.Get() {
					return o.Stop
				}
				return o.Start
			}, true, nil, func() {
				if now := c.Now(); running.Peek() {
					read(now)
					banked = elapsed.Peek()
				} else {
					from = now
					loop.Start()
				}
				running.Set(!running.Peek())
				done("running", "on", running.Peek())
			})
			act(func() string { return fmt.Sprintf(o.Lap, len(laps.Get())+1) }, false, func() bool { return !running.Get() }, func() {
				read(c.Now())
				n := len(laps.Peek()) + 1
				laps.Set(append([]lap{{n, elapsed.Peek() - lapped}}, laps.Peek()...))
				lapped = elapsed.Peek()
				done("lap", "count", n)
			})
			var reset ui.Element
			reset = act(o.Reset, false, func() bool { return running.Get() || elapsed.Get() == 0 }, func() {
				if reset.Focused() {
					// Reset turns off under the focus.
					toggle.Focus(ui.FocusOptions{NoRing: !reset.FocusVisible()})
				}
				banked, lapped = 0, 0
				elapsed.Set(0)
				laps.Set(nil)
				done("reset")
			})
		})
		ui.For(laps, func(l lap) int { return l.n }, func(l lap) {
			ui.Row().BaseStyle(side).Style(wide, fluid(ui.Animation{}), s.Enter(s.Y(-8))).Children(func() {
				kit.Muted(fmt.Sprintf(o.Lap, l.n)).Style(s.Grow(1))
				ui.Text(stopwatch(l.split))
			})
		})
	})
}

// stopwatch writes d as minutes, seconds and hundredths.
func stopwatch(d time.Duration) string {
	cs := d.Milliseconds() / 10
	return fmt.Sprintf("%02d:%02d.%02d", cs/6000, cs/100%60, cs%100)
}
