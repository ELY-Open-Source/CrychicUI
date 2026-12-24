package agent

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	handoffBase = s.Of(s.Gap(12), s.Padding(12))
	handoffSide = s.Of(s.Align(s.Center), s.Gap(4), s.Width(96))
	handoffNote = s.Of(s.Gap(2), s.Padding(8, 12))
)

// AgentHandoff is an arrow between two agents with a note.
func AgentHandoff(from, to, text string, at time.Time) ui.Element {
	if from == "" || to == "" || at.IsZero() {
		panic(fmt.Sprintf("agent: AgentHandoff %q needs two agents and a time", from))
	}
	c := ui.Current()
	root := kit.Card().BaseStyle(handoffBase).Style(filled).Role(ui.RoleStatus).Label(from + " → " + to)
	side := func(name string) {
		ui.Column().BaseStyle(handoffSide).Style(kept).Children(func() {
			display.Avatar(name, nil)
			ui.Text(name).Style(rem(0.85), bold, oneLine)
		})
	}
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			side(from)
			track := ui.Box().BaseStyle(centered, s.Height(24)).Style(s.Grow(1))
			x := growing(900 * time.Millisecond)
			repaint(track, func() { x.Get() })
			track.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				y := r.Y + r.H/2
				p.Fill(ui.Rect{X: r.X, Y: y - 1, W: r.W, H: 2}, s.Palette.Border, 1)
				p.Fill(ui.Rect{X: r.X, Y: y - 1, W: r.W * x.Peek(), H: 2}, s.Palette.Accent, 1)
			}))
			track.Children(func() {
				ui.Box().BaseStyle(centered, s.Size(24)).Style(pill, s.Background(s.Palette.Accent), onAccent).Children(func() {
					glyph(pick(func() bool { return c.Direction() == ui.RightToLeft }, "arrow-left", "arrow-right"))
				})
			})
			side(to)
		})
		ui.Column().BaseStyle(handoffNote).Style(filled, rounded(), s.Background(s.Palette.Surface)).Children(func() {
			if text != "" {
				ui.Text(text).Style(rem(0.9))
			}
			note(func() string {
				return i18n.FormatDate(c.Region().Get().FormatLocale(c.Locale()), at, i18n.DateOptions{Time: i18n.ShortStyle})
			}, 0.75)
		})
	})
}
