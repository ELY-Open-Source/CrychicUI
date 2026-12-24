package mail

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CallScreenOptions word the end button and status lines.
type CallScreenOptions struct{ End, Live, Ended string }

var (
	callBase = s.Of(s.Gap(8), s.Align(s.Center), s.Padding(24, 16))
	callLook = s.Of(filled, s.Background(s.Palette.Text), s.TextColor(s.Palette.Background))
)

// CallScreen shows caller and timer; end cues Close.
func CallScreen(caller string, started time.Time, ended *ui.Signal[bool], o CallScreenOptions) ui.Element {
	c := ui.Current()
	if caller == "" || started.IsZero() || started.After(c.Now()) || ended == nil {
		panic(fmt.Sprintf("mail: CallScreen %q needs a past start and state", caller))
	}
	def(&o.End, "End")
	def(&o.Live, "Connected")
	def(&o.Ended, "Call ended")
	elapsed := callTimer(started, ended)
	root := ui.Column().BaseStyle(callBase).Style(callLook, s.Radius(kit.Radius(1))).Role(ui.RoleGroup)
	kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
	return root.Children(func() {
		callHalo(caller, ended)
		text(caller, 1.1, bold)
		bar(s.Gap(6)).Children(func() {
			ui.Box().BaseStyle(s.Size(6)).Style(pill, s.Background(pick(ended.Get, s.Palette.Danger, s.Palette.Success)))
			text(pick(ended.Get, o.Ended, o.Live), 0.78, s.TextColor(s.Palette.Background.Alpha(0.75))).
				ContentTransition(ui.ContentTransition{})
		})
		kit.Numeric(func() string { return clock(elapsed.Get()) }).BaseStyle(s.Padding(4, 0, 12, 0)).
			Style(s.FontSize(kit.Rem(1.4)), bold)
		roundAction(o.End, always("phone-off"), paint(s.Palette.Danger, s.Palette.AccentText), func() {
			if ended.Peek() {
				return
			}
			ended.Set(true)
			root.SetChanged()
			sound.Play(sound.Close)
			kit.Log("CallScreen", "ended", "seconds", int64(c.Now().Sub(started).Seconds()))
		}).Disabled(ended)
	})
}

// callTimer counts whole seconds until the call ends.
func callTimer(started time.Time, ended *ui.Signal[bool]) *ui.Signal[time.Duration] {
	c := ui.Current()
	read := func() time.Duration { return c.Now().Sub(started).Truncate(time.Second) }
	elapsed, stop := ui.NewSignal(read()), func() {}
	var tick func()
	tick = func() {
		elapsed.Set(read())
		stop = c.After(time.Second-c.Now().Sub(started)%time.Second, tick)
	}
	ui.Watch(ended.Get, func(done, _ bool) {
		stop()
		if done {
			elapsed.Set(read())
			return
		}
		tick()
	})
	ui.OnCleanup(func() { stop() })
	return elapsed
}

// callHalo is the caller's avatar, pulsing while live.
func callHalo(caller string, ended *ui.Signal[bool]) {
	pulse := spin(pick(ended.Get, 0, 1600*time.Millisecond), ui.EaseOut)
	halo := ui.Box().BaseStyle(middle, s.Size(112))
	halo.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		if ended.Peek() {
			return
		}
		cx, cy, inner := r.X+r.W/2, r.Y+r.H/2, r.W*10/28
		rad := inner + (r.W/2-inner)*pulse.Peek()
		p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, s.Palette.Success.Alpha(0.35*(1-pulse.Peek())), rad)
	}))
	repaint(halo, pulse.Get)
	repaint(halo, ended.Get)
	halo.Children(func() { avatar(caller, 20) })
}

// clock formats a length as mm:ss or h:mm:ss.
func clock(d time.Duration) string {
	s := int64(d / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}
