package code

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DebugBarOptions name the five actions and two states.
type DebugBarOptions struct {
	Continue, Over, Into, Out, Stop string
	Paused, Running                 string
	// The five actions; only OnStop runs while the program does.
	OnContinue, OnOver, OnInto, OnOut, OnStop func()
}

var (
	debugBase  = s.Of(across, fixed, s.Gap(4), s.Padding(4, 6))
	statusBase = s.Of(across, fixed, s.Gap(6), s.Padding(4, 10))
	divider    = s.Of(fixed, s.Size(1, s.Px(20)), s.Margin(0, 4))
)

// DebugBar has a status pill and five debugger actions.
func DebugBar(running func() bool, o DebugBarOptions) ui.Element {
	if running == nil {
		running = func() bool { return false }
	}
	def(&o.Continue, "Continue")
	def(&o.Over, "Step over")
	def(&o.Into, "Step in")
	def(&o.Out, "Step out")
	def(&o.Stop, "Stop")
	def(&o.Paused, "Paused")
	def(&o.Running, "Running")
	root := ui.Row().BaseStyle(debugBase).Style(pill, s.AlignSelf(s.Start), s.Background(s.Palette.Background), framed,
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.06)})).FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label("Debug")
	button := func(name, glyph, event string, ink s.Attr, whileRunning bool, on func()) {
		off := func() bool { return running() && !whileRunning }
		// Guarded by hand: Disabled would drop the focus.
		round(always(name), always(glyph), roundBase, func() {
			if ui.Untrack(off) {
				return
			}
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("DebugBar", event)
			if on != nil {
				on()
			}
		}).Style(ink, s.When(off, dimmed, s.Hover(s.Background(s.Palette.SurfaceHover.Alpha(0)))))
	}
	return kit.Arrive(root, kit.From{Y: -8, Fade: 1}, 0).Children(func() {
		ui.Icon(svg("grip-vertical")).Style(square(14), s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
		statusPill(running, o)
		ui.Box().BaseStyle(divider).Style(s.Background(s.Palette.Border))
		plain := s.TextColor(s.Palette.Text)
		button(o.Continue, "play", "continue", s.TextColor(s.Palette.Success), false, o.OnContinue)
		button(o.Over, "redo-dot", "over", plain, false, o.OnOver)
		button(o.Into, "arrow-down-to-dot", "into", plain, false, o.OnInto)
		button(o.Out, "arrow-up-from-dot", "out", plain, false, o.OnOut)
		button(o.Stop, "square", "stop", s.TextColor(s.Palette.Danger), true, o.OnStop)
	})
}

// statusPill says paused or running; running pulses.
func statusPill(running func() bool, o DebugBarOptions) {
	look := func(ink s.Color) s.Attr { return s.Of(s.Background(ink.Alpha(0.12)), s.TextColor(ink)) }
	ui.Row().BaseStyle(statusBase).Style(pill, snappy, look(s.Palette.Warning), s.When(running, look(s.Palette.Success))).Children(func() {
		ui.Show(running, func() {
			beat := ui.Loop(1200*time.Millisecond, ui.EaseInOut)
			ui.Box().BaseStyle(square(8)).Style(pill, s.Background(s.Palette.Success),
				s.Opacity(func() float32 { return 0.4 + 0.6*(1-2*abs(beat.Get()-0.5)) }))
		}, func() {
			ui.Box().BaseStyle(square(8)).Style(pill, s.Background(s.Palette.Warning))
		})
		ui.Text(func() string {
			if running() {
				return o.Running
			}
			return o.Paused
		}).Style(bold, fixed, font(0.75)).ContentTransition(cross)
	})
}
