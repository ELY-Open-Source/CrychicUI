package content

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Footnote is one numbered note.
type Footnote struct{ ID, Text string }

// FootnotesOptions word the list; Back names a back link.
type FootnotesOptions struct{ Title, Back string }

var (
	noteNumber = s.Of(bold, accented, kept, middle, pill, s.Background(s.Palette.Accent.Alpha(0.1)))
	backLook   = s.Of(kept, pill, muted, hoverLook, s.Hover(accented))
)

// Footnotes lists notes; every back click reports; cue Tap.
func Footnotes(notes []Footnote, back *ui.Signal[string], o FootnotesOptions) ui.Element {
	def(&o.Title, "Notes")
	def(&o.Back, "Back to reference %d")
	if len(notes) == 0 || back == nil {
		panic(fmt.Sprintf("content: Footnotes %q needs notes and a back index", o.Title))
	}
	if i := slices.IndexFunc(notes, func(n Footnote) bool { return blank(n.Text) }); i >= 0 {
		panic(fmt.Sprintf("content: Footnotes %q note %d is blank", o.Title, i+1))
	}
	unique("Footnotes", column(notes, func(n Footnote) string { return n.ID }))
	root := ui.Column().BaseStyle(s.Gap(8), s.Padding(12, 0, 0, 0)).Style(filled, above).Role(ui.RoleList)
	return root.Children(func() {
		mute(o.Title, 0.74, bold, fullLine)
		ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			for i, n := range notes {
				arrive(ui.Box().BaseStyle(topped, s.Gap(8)).Style(filled).Role(ui.RoleListItem)).Children(func() {
					say(strconv.Itoa(i+1), 0.66, noteNumber).BaseStyle(s.Width(20), s.Padding(1, 0))
					say(n.Text, 0.8, flexible, s.TextColor(s.Palette.Text.Alpha(0.86)), s.LineHeight(1.5))
					b := kit.Press(ui.ButtonBase().BaseStyle(s.Padding(3)).Style(backLook).Label(fmt.Sprintf(o.Back, i+1)))
					kit.OnClick(b, sound.Tap, func() {
						back.Set(n.ID)
						root.SetChanged()
						kit.Log("Footnotes", "back", "index", i)
					}).Children(func() { glyph("corner-left-up", 14) })
				})
			}
		})
	})
}
