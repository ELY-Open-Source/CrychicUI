package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	collapsing = s.Of(s.AlignSelf(s.Start), s.Overflow(s.Clip), ui.Animate(&ui.Transition{Animation: ui.Snappy, Size: true}))
	tagBase    = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Padding(4, 8), s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	leaving = s.Of(s.Exit(s.Opacity(0)), ui.Animate(&ui.Transition{Opacity: true}))
)

// RemovableTag is a tag whose cross collapses it out.
func RemovableTag(text string, visible *ui.Signal[bool]) ui.Element {
	if visible == nil {
		panic("display: RemovableTag needs visibility")
	}
	root := ui.Box().Style(collapsing)
	return root.Children(func() {
		ui.Show(visible, func() {
			ui.Box().BaseStyle(tagBase).Style(leaving, s.Radius(kit.Radius(1))).Children(func() {
				ui.Text(text).Style(s.FontSize(kit.Rem(0.85)))
				cross := kit.Press(ui.ButtonBase().Label("Remove " + text).Style(s.TextColor(s.Palette.TextMuted)))
				kit.OnClick(cross, sound.Delete, func() {
					visible.Set(false)
					root.SetChanged()
					kit.Log("RemovableTag", "removed")
				}).Children(func() { ui.Text("×") })
			})
		})
	})
}
