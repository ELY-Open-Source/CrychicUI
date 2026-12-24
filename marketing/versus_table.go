package marketing

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Versus is one feature row; Us and Them mark it.
type Versus struct {
	ID, Feature string
	Us, Them    bool
}

// VersusTableOptions word the table; Yes and No name the marks.
type VersusTableOptions struct{ Title, Yes, No string }

var (
	versusRow  = s.Of(filled, s.BorderColor(s.Palette.Border))
	underlined = s.BorderWidth(0, 0, 1, 0)
	oursLook   = s.Background(s.Palette.Accent.Alpha(0.06))
)

// VersusTable compares us with them.
func VersusTable(us, them string, rows []Versus, o VersusTableOptions) ui.Element {
	def(&o.Yes, "Yes")
	def(&o.No, "No")
	if blank(us) || blank(them) || us == them || len(rows) == 0 {
		panic(fmt.Sprintf("marketing: VersusTable %q needs two different names and rows", o.Title))
	}
	distinct("VersusTable", o.Title, rows, func(r Versus) string { return r.Feature }, func(r Versus) string { return r.ID })
	root := card().Style(clipped).Role(ui.RoleTable)
	if o.Title != "" {
		root.Label(o.Title)
	}
	return root.Children(func() {
		if o.Title != "" {
			say(o.Title, 1, bold, filled).BaseStyle(s.Padding(16, 16, 8, 16))
		}
		ui.Box().BaseStyle(s.Direction(s.Horizontal)).Style(versusRow, underlined).Role(ui.RoleRow).Children(func() {
			ui.Box().Style(flexible).Role(ui.RoleColumnHeader)
			name := func(text string, look ...s.Attr) {
				say(text, 0.8, bold, kept, line, s.TextAlign(s.Center), s.Of(look...)).
					BaseStyle(s.Width(80), s.Padding(10, 4)).Role(ui.RoleColumnHeader)
			}
			name(us, accented, oursLook)
			name(them, muted)
		})
		ui.Column().Style(filled).Children(func() {
			arrive := kit.Stagger()
			for i, r := range rows {
				row := ui.Box().BaseStyle(s.Direction(s.Horizontal)).Style(versusRow).Role(ui.RoleRow)
				if i < len(rows)-1 {
					row.Style(underlined)
				}
				arrive(row).Children(func() {
					say(r.Feature, 0.82, flexible).BaseStyle(s.Padding(10, 16)).Role(ui.RoleRowHeader)
					versusMark(r.Us, o, oursLook)
					versusMark(r.Them, o)
				})
			}
		})
	})
}

// versusMark is a check or a cross in its column.
func versusMark(has bool, o VersusTableOptions, look ...s.Attr) {
	mark, label, ink := "x", o.No, s.Palette.TextMuted
	if has {
		mark, label, ink = "check", o.Yes, s.Palette.Success
	}
	ui.Box().BaseStyle(centered, s.Width(80)).Style(kept, s.AlignSelf(s.Stretch), s.Of(look...)).Role(ui.RoleCell).
		Children(func() { glyph(mark, 16).Style(s.TextColor(ink)).Label(label) })
}
