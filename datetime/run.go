package datetime

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// run is a timer that counts left down while running.
type run struct {
	c       *ui.Context
	name    string
	root    ui.Element
	running *ui.Signal[bool]
	left    *ui.Signal[time.Duration]
	ends    time.Time
	cancel  func()
	// done runs at zero and stops or refills the run.
	done func(r *run)
	keep handoff
}

// newRun is a resting timer for the component name.
func newRun(total time.Duration, root ui.Element, name string, done func(r *run)) *run {
	r := &run{c: ui.Current(), name: name, root: root, running: ui.NewSignal(false), left: ui.NewSignal(total),
		cancel: func() {}, done: done}
	ui.OnCleanup(func() { r.cancel() })
	return r
}

// advance reads the clock and waits for the next second.
func (r *run) advance() {
	r.cancel()
	r.left.Set(max(r.ends.Sub(r.c.Now()), 0))
	if r.left.Peek() == 0 {
		r.done(r)
	}
	if left := r.left.Peek(); r.running.Peek() {
		r.cancel = r.c.After(min(left, left%time.Second+time.Millisecond), r.advance)
	}
}

// fill gives a running timer d more to count.
func (r *run) fill(d time.Duration) {
	r.left.Set(d)
	r.ends = r.c.Now().Add(d)
}

// halt stops the clock where it is.
func (r *run) halt() {
	r.cancel()
	r.running.Set(false)
}

// toggle is a Start button that turns into Pause.
func (r *run) toggle(begin, pause string) {
	ui.Show(r.running, func() {
		r.keep.made(button.Outline(pause, func() {
			r.keep.take(r.keep.now)
			r.advance()
			if !r.running.Peek() {
				return
			}
			r.halt()
			r.root.SetChanged()
			kit.Log(r.name, "paused")
		}))
	}, func() {
		r.keep.made(button.Solid(begin, func() {
			r.keep.take(r.keep.now)
			r.fill(r.left.Peek())
			r.running.Set(true)
			r.advance()
			r.root.SetChanged()
			kit.Log(r.name, "started")
		}).Disabled(func() bool { return r.left.Get() == 0 }))
	})
}
