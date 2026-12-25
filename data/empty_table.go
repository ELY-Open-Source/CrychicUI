package data

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EmptyTableOptions tune an EmptyTable.
type EmptyTableOptions struct {
	// Icon is a Lucide name; "inbox" when empty.
	Icon string
}

// EmptyTable is a table head over a message and action.
func EmptyTable(label string, cols []Column, text, action string, act func(), o EmptyTableOptions) ui.Element {
	columns("EmptyTable", label, cols)
	if text == "" || action == "" || act == nil {
		panic(who("EmptyTable", label) + " needs text and an action")
	}
	def(&o.Icon, "inbox")
	picture := icon.Must(o.Icon)
	return frame(label).Children(func() {
		ui.Column().Style(filled).Role(ui.RoleTable).Label(label).Children(func() { head(slots(cols), nil) })
		box := ui.Column().BaseStyle(s.Align(s.Center), s.Gap(12), s.Padding(32, 16)).Style(filled)
		kit.Arrive(box, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
			ui.Icon(picture).Style(s.Size(kit.Space(6)), s.Height(kit.Space(6)), muted)
			kit.Muted(text)
			button.Solid(action, func() {
				kit.Log("EmptyTable", "action")
				act()
			}).Style(s.AlignSelf(s.Center))
		})
	})
}
