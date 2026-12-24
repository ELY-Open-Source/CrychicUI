package media

import (
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// advance runs pos while playing; step hears starts and frames.
func advance(root ui.Element, component string, pos *ui.Signal[time.Duration], total time.Duration, playing *ui.Signal[bool], step func(restart bool)) {
	loop := ui.OnFrame(func(f ui.Frame) bool {
		if !playing.Peek() {
			return false
		}
		pos.Set(min(total, pos.Peek()+f.Delta))
		if pos.Peek() >= total {
			playing.Set(false)
			root.SetChanged()
			kit.Log(component, "ended")
			return false
		}
		if step != nil {
			step(false)
		}
		return true
	})
	loop.Stop()
	ui.Watch(playing.Get, func(on, _ bool) {
		if !on {
			loop.Stop()
			return
		}
		if pos.Peek() >= total {
			pos.Set(0)
		}
		if step != nil {
			step(true)
		}
		loop.Start()
	})
}

// paced moves at on each time; run is its progress.
func paced[T any, K comparable](root ui.Element, component string, items []T, key func(T) K, at *ui.Signal[K], shown func() int, every time.Duration, around bool) (run *ui.Animated) {
	c, n := ui.Current(), len(items)
	run = ui.NewAnimated(0, ui.Animation{})
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	ui.Watch(shown, func(i, _ int) {
		stop()
		stop = func() {}
		if around && n == 1 {
			run.Jump(1)
			return
		}
		// Play starts from the value shown.
		run.Jump(0)
		run.Play([]ui.Keyframe{{Value: 0}, {At: every, Value: 1}})
		if !around && i == n-1 {
			return
		}
		stop = c.After(every, func() {
			to := (i + 1) % n
			at.Set(key(items[to]))
			root.SetChanged()
			kit.Log(component, "advanced", "index", to)
		})
	})
	return run
}

// moving follows playing where motion is welcome.
func moving(playing func() bool) func() bool {
	c := ui.Current()
	// Read first, so that a fixed playing still follows it.
	return func() bool { return !c.Preferences().ReduceMotion && playing() }
}

// spin turns from 0 to 1, coasting to rest.
func spin(playing func() bool, rps float32) *ui.Signal[float32] {
	live, turn := moving(playing), ui.NewSignal(float32(0))
	speed := ui.AnimateTo(func() float32 { return rps * unit(live()) }, ui.Smooth)
	loop := ui.OnFrame(func(f ui.Frame) bool {
		turn.Set(float32(math.Mod(float64(turn.Peek())+float64(speed.Peek())*f.Delta.Seconds(), 1)))
		return speed.Peek() != 0
	})
	loop.Stop()
	ui.Watch(func() bool { return speed.Get() != 0 }, func(on, _ bool) {
		if on {
			loop.Start()
		}
	})
	return turn
}

// bands gives n sprung bar heights from 0 to 1.
func bands(n int, playing func() bool) []*ui.Animated {
	type state struct{ playing, live bool }
	c, live := ui.Current(), moving(playing)
	now := func() state { return state{playing(), live()} }
	aim := func(i int, st state, at time.Time) float32 {
		f := float64(i) / float64(n)
		switch {
		case st.live:
			sec := float64(at.UnixMilli()%600000) / 1000
			return float32((0.15 + 0.85*math.Abs(math.Sin(sec*(2.1+1.7*f)+float64(i)*0.9))) * (1 - 0.55*f))
		case st.playing:
			return float32(0.6 * (1 - 0.55*f))
		}
		return 0.06
	}
	bars, first := make([]*ui.Animated, n), ui.Untrack(now)
	for i := range bars {
		bars[i] = ui.NewAnimated(aim(i, first, c.Now()), ui.Snappy)
	}
	loop := ui.OnFrame(func(f ui.Frame) bool {
		for i, b := range bars {
			b.Set(aim(i, state{true, true}, f.Now))
		}
		return true
	})
	loop.Stop()
	ui.Watch(now, func(st, _ state) {
		if st.live {
			loop.Start()
			return
		}
		loop.Stop()
		for i, b := range bars {
			b.Set(aim(i, st, time.Time{}))
		}
	})
	return bars
}
