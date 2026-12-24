package content

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PrevNextOptions word the two links.
type PrevNextOptions struct{ Prev, Next string }

var (
	stepBase = s.Of(across, s.Gap(12), s.Padding(12, 16))
	sideLook = s.Of(quietLook, s.Hover(s.BorderColor(s.Palette.Accent)))
)

// PrevNext steps to a neighboring page; cue Tap.
func PrevNext(pages []Page, current *ui.Signal[string], o PrevNextOptions) ui.Element {
	def(&o.Prev, "Previous")
	def(&o.Next, "Next")
	distinct("PrevNext", pages, pageTitle, pageID)
	bad := fmt.Sprintf("content: PrevNext needs pages and a current one, got %d pages", len(pages))
	if len(pages) == 0 || current == nil {
		panic(bad)
	}
	at := ui.NewMemo(func() int {
		i := slices.IndexFunc(pages, func(p Page) bool { return p.ID == current.Get() })
		if i < 0 {
			panic(bad)
		}
		return i
	})
	root := ui.Box().BaseStyle(across, wraps, s.Gap(12)).Style(filled).Role(ui.RoleToolbar)
	side := func(by int, label, mark string) {
		half := s.Of(s.Grow(1), s.Basis(kit.Space(40)))
		there := func() bool { i := at.Get() + by; return i >= 0 && i < len(pages) }
		ui.Show(there, func() {
			var last string
			title := func() string {
				if there() {
					last = pages[at.Get()+by].Title
				}
				return last
			}
			b := kit.Press(ui.ButtonBase().BaseStyle(stepBase).Style(half, s.MinWidth(0), rounded(1.5), sideLook).Label(title).Group())
			kit.OnClick(b, sound.Tap, func() {
				to := at.Peek() + by
				current.Set(pages[to].ID)
				root.SetChanged()
				kit.Log("PrevNext", "page", "index", to)
			}).Children(func() { stepFace(by, label, mark, title) })
		}, func() { ui.Box().Style(half) })
	}
	return root.Children(func() {
		side(-1, o.Prev, "chevron-left")
		side(1, o.Next, "chevron-right")
	})
}

// stepFace is a label over a title beside an arrow.
func stepFace(by int, label, mark string, title func() string) {
	arrow := func() { glyph(mark, 18).Style(accented, snappy, s.GroupHover(s.X(4*float32(by)))) }
	align := s.Start
	if by < 0 {
		arrow()
	} else {
		align = s.End
	}
	ui.Column().BaseStyle(s.Gap(2), s.Align(align)).Style(flexible).Children(func() {
		mute(label, 0.72, line).BaseStyle(s.MaxWidth(240))
		say(title, 0.9, bold, accented, fullLine, s.TextAlign(align))
	})
	if by > 0 {
		arrow()
	}
}
