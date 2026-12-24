package overlay

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SessionTimeoutOptions tune a SessionTimeout.
type SessionTimeoutOptions struct {
	Title, Stay, Leave string
	// Text takes the seconds left.
	Text string
	// OnAction runs with "stay", "leave" or, at zero, "expire".
	OnAction func(id string)
	// OnClose runs as the user dismisses it.
	OnClose func()
}

// tick swings the clock as a pendulum.
var tick = []ui.Keyframe{{Value: -6}, {At: 500 * time.Millisecond, Value: 6, Ease: ui.EaseInOut},
	{At: time.Second, Value: -6, Ease: ui.EaseInOut}}

// SessionTimeout counts down to deadline; it closes itself at zero.
func SessionTimeout(deadline func() time.Time, open *ui.Signal[bool], o SessionTimeoutOptions) {
	const bad = "overlay: SessionTimeout needs a deadline and open"
	if deadline == nil || open == nil {
		panic(bad)
	}
	def(&o.Title, "Still there?")
	def(&o.Text, "You will be signed out in %d s.")
	def(&o.Stay, "Stay signed in")
	def(&o.Leave, "Sign out")
	c, secs, stop := ui.Current(), ui.NewSignal(int64(0)), func() {}
	ui.OnCleanup(func() { stop() })
	var count func(at time.Time)
	count = func(at time.Time) {
		stop()
		if !open.Peek() {
			return
		}
		left := at.Sub(c.Now())
		if left <= 0 {
			open.Set(false)
			kit.Log("SessionTimeout", "expired")
			tell(o.OnAction, "expire")
			return
		}
		n := int64((left + time.Second - 1) / time.Second)
		secs.Set(n)
		stop = c.After(left-time.Duration(n-1)*time.Second, func() { count(at) })
	}
	type run struct {
		at time.Time
		on bool
	}
	ui.Watch(func() run {
		at := deadline()
		if at.IsZero() {
			panic(bad)
		}
		return run{at, open.Get()}
	}, func(r, _ run) { count(r.at) })
	shut := func(why, id string) func() {
		return func() {
			open.Set(false)
			sound.Play(sound.Tap)
			kit.Log("SessionTimeout", why)
			tell(o.OnAction, id)
		}
	}
	moved(open.Get, "SessionTimeout", sound.Warning)
	dialog(open, o.OnClose, o.Title, 360, func() {
		ui.Box().BaseStyle(line, s.Gap(8)).Children(func() {
			glyph("timer").Style(s.TextColor(s.Palette.Warning),
				ui.LivePose(ui.AnimatedPose{Rotate: ui.Keyframes(tick, ui.KeyframeOptions{Repeat: ui.RepeatForever})}))
			ui.Text(o.Title).Style(bold, s.FontSize(kit.Rem(1.1)))
		})
		kit.Numeric(func() string { return fmt.Sprintf(o.Text, secs.Get()) }).Style(s.TextColor(s.Palette.TextMuted))
		ui.Box().BaseStyle(atEnd).Style(filled).Children(func() {
			quiet(o.Leave, shut("left", "leave"))
			primary(o.Stay, accent, shut("stayed", "stay"))
		})
	})
}
