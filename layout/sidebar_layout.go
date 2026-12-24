package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SidebarLayout puts a side column by main; side springs open.
func SidebarLayout(open *ui.Signal[bool], side, main func()) ui.Element {
	if open == nil {
		panic("layout: SidebarLayout needs open")
	}
	need("SidebarLayout", "side", side)
	need("SidebarLayout", "main", main)
	full := kit.Rem(16)
	wide := ui.AnimateTo(func() float32 {
		if open.Get() {
			return full()
		}
		return 0
	}, ui.Snappy)
	root := ui.Row().Style(filled, s.Align(s.Stretch))
	return root.Children(func() {
		ui.Column().Style(s.Overflow(s.ClipX), s.Background(s.Palette.Surface), s.Width(wide.Get)).Children(func() {
			ui.Column().BaseStyle(s.Padding(12), s.Gap(4)).Style(s.Width(full), s.Grow(1)).Children(side)
		})
		ui.Column().Style(equal).Children(func() {
			b := ui.Button("").Label("Toggle sidebar").Style(s.Margin(kit.Space(2))).Children(func() {
				ui.Icon(func() *ui.SVG {
					if open.Get() {
						return icon.Must("panel-left-close")
					}
					return icon.Must("panel-left-open")
				}).Style(iconSize).ContentTransition(ui.ContentTransition{Animation: brisk})
			})
			kit.OnClick(kit.Press(b), sound.Toggle, func() {
				on := !open.Peek()
				open.Set(on)
				root.SetChanged()
				kit.Log("SidebarLayout", "toggled", "open", on)
			})
			ui.Column().Style(s.Grow(1)).Children(main)
		})
	})
}
