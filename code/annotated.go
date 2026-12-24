package code

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	marginBase = s.Of(flush, fixed, s.Width(184), s.Gap(8), s.Padding(0, 0, 0, 12))
	badgeBase  = s.Of(middle, square(20))
)

// Note is a numbered remark on one line.
type Note struct {
	Line int
	Text string
}

// Annotated shows code with numbered notes beside its lines.
func Annotated(lang, code string, notes []Note) ui.Element {
	if code == "" || len(notes) == 0 {
		panic("code: Annotated needs code and notes")
	}
	n := len(linesOf(code))
	byLine := map[int]int{}
	last := 0
	for i, nt := range notes {
		if nt.Line < 1 || nt.Line > n || nt.Line <= last || nt.Text == "" {
			panic(fmt.Sprintf("code: Annotated notes must be ascending lines from 1 to %d with text", n))
		}
		byLine[nt.Line] = i + 1
		last = nt.Line
	}
	root := ui.Column().Style(surface, rounded()).Role(ui.RoleGroup).Label(lang)
	return kit.Arrive(root, kit.From{Fade: 1}, 0).Children(func() {
		codeBody(lang, code, true, func(i int, row ui.Element) {
			if byLine[i+1] > 0 {
				row.Style(s.Background(s.Palette.Accent.Alpha(0.07)))
			}
		}, func(i int) {
			margin := ui.Row().BaseStyle(marginBase).Style(s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border))
			m := byLine[i+1]
			if m == 0 {
				return
			}
			kit.Arrive(margin, kit.From{X: 8, Fade: 1}, time.Duration(m)*80*time.Millisecond).Role(ui.RoleGroup).Label(notes[m-1].Text)
			margin.Children(func() {
				ui.Box().BaseStyle(badgeBase).Style(pill, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).Children(func() {
					ui.Text(strconv.Itoa(m)).Style(bold, font(0.7))
				})
				ui.Text(notes[m-1].Text).Style(grows, s.LineHeight(1.4), font(0.8))
			})
		})
	})
}
