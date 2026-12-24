package project

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Change is one changelog entry; Who, From, To optional.
type Change struct {
	ID, Who, Text, Time, From, To string
}

// ChangesOptions word the card.
type ChangesOptions struct{ Title, Empty string }

// Changes shows a task changelog on a rail.
func Changes[V ui.ListValue[Change]](entries V, o ChangesOptions) ui.Element {
	def(&o.Title, "History")
	def(&o.Empty, "No changes yet")
	read := kit.List[Change](entries)
	if read == nil {
		panic(fmt.Sprintf("project: Changes %q requires non-nil entries", o.Title))
	}
	id := func(entry Change) string { return entry.ID }
	now := ui.NewMemoFunc(func() []Change {
		all := read()
		for i, entry := range all {
			if entry.Text == "" || entry.Time == "" || (entry.From == "") != (entry.To == "") {
				panic(fmt.Sprintf("project: Changes %q entry %d needs text, time, and both or neither of from and to", o.Title, i))
			}
		}
		kit.Unique(all, id, fmt.Sprintf("project: Changes %q", o.Title))
		return all
	}, nil)
	soft := blend(s.Palette.Text, s.Palette.TextMuted, 0.4)
	return card().Children(func() {
		kit.CardHead("history", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(len(now.Get())) }, s.Palette.TextMuted)
		})
		ui.Column().BaseStyle(s.Padding(12)).Style(filled).Children(func() {
			ui.Show(func() bool { return len(now.Get()) == 0 }, func() {
				ui.Box().BaseStyle(across, s.Gap(8)).Style(muted).Children(func() {
					glyph("history", 16)
					ui.Text(o.Empty).Style(rem(0.8), kept)
				})
			})
			arrive := kit.Stagger()
			rows(now.Get, id, func(k string, entry func() Change) {
				who, from := func() string { return entry().Who }, func() string { return entry().From }
				named := func() bool { return who() != "" }
				arrive(ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(10)).Style(filled)).Children(func() {
					ui.Column().BaseStyle(s.Width(28), s.Align(s.Center)).Style(kept).Children(func() {
						ui.Show(named, func() { face(who, 7, 0.55) }, func() {
							ui.Box().BaseStyle(centered, s.Size(28)).Children(func() {
								ui.Box().BaseStyle(s.Size(10)).Style(s.Radius(999), s.Background(s.Palette.Accent))
							})
						})
						ui.Show(func() bool {
							all := now.Get()
							i := slices.IndexFunc(all, func(entry Change) bool { return entry.ID == k })
							return i >= 0 && i < len(all)-1
						}, func() {
							ui.Box().BaseStyle(s.MinHeight(8)).Style(s.Width(1), s.Grow(1), s.Background(s.Palette.Border))
						})
					})
					ui.Column().BaseStyle(s.Gap(4), s.Padding(4, 0, 12, 0)).Style(flexible).Children(func() {
						ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(6)).Style(filled).Children(func() {
							ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(4)).Style(flexible).Children(func() {
								ui.Show(named, func() { ui.Text(who).Style(rem(0.8), bold, kept) })
								ui.Text(func() string { return entry().Text }).Style(rem(0.8), s.TextColor(soft), s.MinWidth(0))
							})
							kit.Muted(func() string { return entry().Time }).Style(rem(0.7), kept)
						})
						ui.Show(func() bool { return from() != "" }, func() {
							ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(6)).Style(filled).Children(func() {
								tag(from, always(s.Palette.TextMuted))
								glyph("arrow-right", 12).Style(muted)
								tag(func() string { return entry().To }, always(s.Palette.Accent))
							})
						})
					})
				})
			})
		})
	})
}
