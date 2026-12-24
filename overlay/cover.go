package overlay

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	stackBase = s.Of(s.Columns(s.Tracks(s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))))
	cell      = s.Of(s.ColumnStart(1), s.RowStart(1))
	// fadeOut fades a veil away as it goes.
	fadeOut = s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond}, Opacity: true}), s.Exit(s.Opacity(0)))

	veilBase = s.Of(s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Padding(16))
)

// cover veils content in one cell, disabling it.
func cover(on func() bool, blur func() float32, content, veil func()) {
	k := ui.AnimateTo(func() float32 { return blur() * unit(on()) }, ui.Smooth)
	ui.Box().BaseStyle(stackBase).Style(filled).Children(func() {
		ui.Box().Style(cell, s.Blur(k.Get)).Disabled(on).Children(content)
		ui.Show(on, func() {
			v := ui.Box().BaseStyle(s.Align(s.Center), s.Justify(s.Center)).Style(cell, fadeOut).OnHover(func(bool) {})
			kit.Arrive(v, kit.From{Fade: 1}, 0).Children(veil)
		})
	})
}

func sharp() float32 { return 0 }

// card is a centered panel: icon, title, text, then actions.
func card[B ui.StringValue](title string, text B, name string, actions func()) {
	read := str(text)
	ui.Column().BaseStyle(s.Width(288), s.Padding(20), s.Gap(8), s.Align(s.Center)).Style(popped, s.Radius(kit.Radius(1))).
		Role(ui.RoleGroup).Label(title).Children(func() {
		badge(name, 40, round)
		ui.Text(title).Style(bold)
		ui.Show(func() bool { return read() != "" }, func() { kit.Muted(text).Style(s.TextAlign(s.Center)) })
		actions()
	})
}
