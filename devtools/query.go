package devtools

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QueryOptions word the editor; Line and Lines take a count.
type QueryOptions struct{ Title, Database, Placeholder, Run, Line, Lines string }

// Query edits SQL; run skips blank SQL; cue Tap.
func Query(sql *ui.Signal[string], run func(), o QueryOptions) ui.Element {
	def(&o.Title, "Query")
	if sql == nil || run == nil {
		panic(fmt.Sprintf("devtools: Query %q needs SQL state", o.Title))
	}
	def(&o.Placeholder, "SELECT * FROM orders LIMIT 10;")
	def(&o.Run, "Run")
	def(&o.Line, "%d line")
	def(&o.Lines, "%d lines")
	blank := func() bool { return strings.TrimSpace(sql.Get()) == "" }
	root := card(ui.RoleGroup)
	return root.Children(func() {
		kit.CardHead("square-terminal", o.Title, func() {
			if o.Database != "" {
				kit.Chip(o.Database, s.Palette.Accent)
			}
		})
		ui.Column().BaseStyle(s.Padding(10, 12)).Style(underRule, snappy, s.Background(s.Palette.SurfaceHover.Alpha(0.5)),
			s.FocusWithin(s.BorderColor(s.Palette.Accent))).Children(func() {
			in := ui.TextAreaBase(sql).Placeholder(o.Placeholder).Lines(4, 10)
			in.Label(o.Title).Style(mono, rem(0.8), filled)
			in.OnChange(func() {
				root.SetChanged()
				kit.Log("Query", "edited", "runes", utf8.RuneCountInString(sql.Peek()))
			})
		})
		ui.Box().BaseStyle(across, s.Gap(8), s.Padding(8, 12)).Style(filled).Children(func() {
			kit.Muted(func() string {
				if n := strings.Count(sql.Get(), "\n") + 1; n > 1 {
					return fmt.Sprintf(o.Lines, n)
				}
				return fmt.Sprintf(o.Line, 1)
			}).Style(rem(0.72), restLine)
			b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(6), s.Padding(6, 12)).Style(kept, snappy, s.Radius(kit.Radius(1)),
				s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Hover(s.Background(s.Palette.AccentHover))))
			b.Label(o.Run).Disabled(blank).OnClick(func() {
				if ui.Untrack(blank) {
					return
				}
				sound.Play(sound.Tap)
				kit.Log("Query", "run", "runes", utf8.RuneCountInString(sql.Peek()))
				run()
			}).Children(func() {
				glyph("play", 14)
				ui.Text(o.Run).Style(rem(0.8), bold, kept)
			})
		})
	})
}
