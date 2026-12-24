package learn

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Highlight is a quoted passage and note; Tint is 0–3.
type Highlight struct {
	ID, Quote, Note, Where string
	Tint                   int
}

// NotesOptions word the list; Count takes a number.
type NotesOptions struct{ Title, Count, One, Empty string }

var noteInks = [...]s.Color{s.Palette.Warning, s.Palette.Success, s.Palette.Accent, s.Palette.Danger}

// Notes lists highlights, each with its note.
func Notes[V ui.ListValue[Highlight]](items V, o NotesOptions) ui.Element {
	def(&o.Title, "Highlights")
	read := kit.List[Highlight](items)
	if read == nil {
		read = func() []Highlight { return nil }
	}
	notes := listed(fmt.Sprintf("learn: Notes %q", o.Title), read, func(h Highlight) string { return h.ID }, func(all []Highlight) {
		for i, h := range all {
			if blank(h.Quote) || h.Tint < 0 || h.Tint > 3 {
				panic(fmt.Sprintf("learn: Notes %q highlight %d needs a quote and a tint of 0 to 3", o.Title, i))
			}
		}
		unique("Notes", column(all, func(h Highlight) string { return h.Quote }))
	})
	def(&o.Count, "%d highlights")
	def(&o.One, "1 highlight")
	def(&o.Empty, "No highlights yet")
	return card().Role(ui.RoleList).Label(o.Title).Children(func() {
		kit.CardHead("highlighter", o.Title, func() {
			kit.Chip(func() string {
				if n := len(notes.all.Get()); n != 1 {
					return fmt.Sprintf(o.Count, n)
				}
				return o.One
			}, s.Palette.Accent)
		})
		ui.Column().BaseStyle(s.Gap(12), s.Padding(12)).Style(filled).Children(func() {
			ui.Show(func() bool { return len(notes.all.Get()) == 0 }, func() {
				ui.Column().BaseStyle(s.Gap(8), s.Align(s.Center), s.Padding(20)).Style(filled, muted).Children(func() {
					glyph("highlighter", 24)
					ui.Text(o.Empty).Style(rem(0.82), filled, middle)
				})
			})
			arrive := kit.Stagger()
			notes.each(func(_ string, note func() Highlight, _ func() int) {
				arrive(ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12)).Style(filled)).
					Children(func() { noteRow(note) })
			})
		})
	})
}

// noteRow is a tinted bar, the quote, note and place.
func noteRow(note func() Highlight) {
	ink := func() s.Color { return noteInks[note().Tint] }
	ui.Box().BaseStyle(s.Width(3)).Style(kept, round, s.Background(ink))
	ui.Column().BaseStyle(s.Gap(6)).Style(flexible).Children(func() {
		ui.Box().BaseStyle(s.Padding(4, 8)).Style(filled, s.Radius(kit.Radius(0.6)), s.Background(faint(ink, 0.16))).Children(func() {
			ui.Text(func() string { return note().Quote }).Style(s.Font("serif"), rem(0.86), filled)
		})
		ui.Show(func() bool { return note().Note != "" }, func() {
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(6)).Style(filled).Children(func() {
				glyph("sticky-note", 14).Style(muted, s.AlignSelf(s.Start))
				ui.Text(func() string { return note().Note }).Style(rem(0.78), flexible)
			})
		})
		ui.Show(func() bool { return note().Where != "" }, func() {
			kit.Muted(func() string { return note().Where }).Style(rem(0.66), fullLine)
		})
	})
}
