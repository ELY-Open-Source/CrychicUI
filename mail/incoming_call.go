package mail

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IncomingCallOptions word the answers and status lines.
type IncomingCallOptions struct{ Accept, Decline, Calling, Accepted, Declined string }

// IncomingCall accepts or declines a pulsing call; cue Notify.
func IncomingCall(caller string, accepted, declined *ui.Signal[bool], o IncomingCallOptions) ui.Element {
	if caller == "" || accepted == nil || declined == nil {
		panic(fmt.Sprintf("mail: IncomingCall %q needs caller and state", caller))
	}
	def(&o.Accept, "Accept")
	def(&o.Decline, "Decline")
	def(&o.Calling, "Incoming call")
	def(&o.Accepted, "Call accepted")
	def(&o.Declined, "Call declined")
	done := ui.NewMemo(func() bool { return accepted.Get() || declined.Get() })
	root := card(s.Gap(6), s.Align(s.Center), s.Padding(20, 16))
	answer := func(value *ui.Signal[bool], event string) func() {
		return func() {
			if done.Peek() {
				return
			}
			value.Set(true)
			root.SetChanged()
			sound.Play(sound.Notify)
			kit.Log("IncomingCall", event)
		}
	}
	return root.Children(func() {
		callRings(caller, done)
		text(caller, 1.05, bold)
		quiet(func() string {
			switch {
			case accepted.Get():
				return o.Accepted
			case declined.Get():
				return o.Declined
			}
			return o.Calling
		}, 0.8).ContentTransition(ui.ContentTransition{})
		bar(s.Gap(48), s.Padding(12, 0, 0, 0)).Children(func() {
			roundAction(o.Decline, always("phone-off"), paint(s.Palette.Danger, s.Palette.AccentText), answer(declined, "declined")).Disabled(done)
			roundAction(o.Accept, always("phone"), paint(s.Palette.Success, s.Palette.AccentText), answer(accepted, "accepted")).Disabled(done)
		})
	})
}

// callRings are rings leaving the avatar until answered.
func callRings(caller string, done *ui.Memo[bool]) {
	phase := spin(pick(done.Get, 0, 1500*time.Millisecond), ui.Linear)
	rings := ui.Box().BaseStyle(middle, s.Size(120))
	rings.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		if done.Peek() {
			return
		}
		inner := r.W * 8 / 30
		for _, lag := range []float32{0, 0.5} {
			k := phase.Peek() + lag
			if k > 1 {
				k--
			}
			var ring ui.Path
			ring.Circle(r.X+r.W/2, r.Y+r.H/2, inner+(r.W/2-inner)*k)
			p.StrokePath(&ring, 1.5, s.Palette.Accent.Alpha(0.6*(1-k)))
		}
	}))
	repaint(rings, phase.Get)
	repaint(rings, done.Get)
	rings.Children(func() { avatar(caller, 16) })
}
