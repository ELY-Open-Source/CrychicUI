package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	paneHead = s.Of(s.Width(s.Fill), s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}))
	paneTurn = s.Of(iconSize, ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}))
)

// Pane folds content under a title; chevron turns.
func Pane[V ui.StringValue](title V, open *ui.Signal[bool], content func()) ui.Element {
	if open == nil {
		panic("layout: Pane needs open")
	}
	need("Pane", "title", title)
	need(titled("Pane", title), "content", content)
	root := ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(kit.Radius(1)), s.Overflow(s.Clip))
	return root.Children(func() {
		head := ui.ButtonBase().BaseStyle(rowed, s.NoShrink(true), s.Gap(8), s.Padding(8, 12)).Style(paneHead).Expanded(open)
		kit.OnClick(head, sound.Toggle, func() {
			on := !open.Peek()
			open.Set(on)
			root.SetChanged()
			kit.Log("Pane", "toggled", "open", on)
		}).Children(func() {
			ui.Icon(icon.Must("chevron-down")).Style(paneTurn, s.When(func() bool { return !open.Get() }, s.Rotate(-90)))
			ui.Text(title).Style(s.FontWeight(s.Bold))
		})
		Collapse(open, func() {
			ui.Divider()
			ui.Column().BaseStyle(s.Padding(12), s.Gap(8)).Children(content)
		})
	})
}
