package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HolyGrailSlots fill a HolyGrail; only Main is required.
type HolyGrailSlots struct {
	Header, Nav, Main, Aside, Footer func()
}

// slotLook grows a slot in and out along its parent.
var slotLook = s.Of(ui.Animate(&ui.Transition{Animation: brisk, Colors: true, Opacity: true, Position: true, Size: true}), s.Enter(s.Collapse(true), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)))

// HolyGrail lays out header, nav, main, aside and footer.
func HolyGrail(slots func() HolyGrailSlots) ui.Element {
	need("HolyGrail", "slots", slots)
	read := func() HolyGrailSlots {
		all := slots()
		if all.Main == nil {
			panic("layout: HolyGrail needs Main")
		}
		return all
	}
	slot := func(pick func(HolyGrailSlots) func(), look ...s.Attr) {
		ui.Show(func() bool { return pick(read()) != nil }, func() {
			ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(slotLook).Style(look...).Children(pick(ui.Untrack(read)))
		})
	}
	side := s.Width(kit.Rem(12))
	return ui.Column().Style(filled).Children(func() {
		slot(func(a HolyGrailSlots) func() { return a.Header }, s.Background(s.Palette.Surface))
		ui.Row().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
			slot(func(a HolyGrailSlots) func() { return a.Nav }, side)
			slot(func(a HolyGrailSlots) func() { return a.Main }, equal)
			slot(func(a HolyGrailSlots) func() { return a.Aside }, side)
		})
		slot(func(a HolyGrailSlots) func() { return a.Footer }, s.Background(s.Palette.Surface))
	})
}
