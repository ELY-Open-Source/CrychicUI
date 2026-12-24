package code

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	gutterBase = s.Of(across, s.Gap(8), s.Padding(0, 12, 0, 4))
	stopFace   = s.Of(across, s.Gap(6))
	stopDot    = s.Of(bouncy, pill, s.Background(s.Palette.Danger.Alpha(0)), s.Scale(0.6),
		s.GroupHover(s.Background(s.Palette.Danger.Alpha(0.35))))
	stopOn = s.Of(s.Background(s.Palette.Danger), s.Scale(1), s.GroupHover(s.Background(s.Palette.Danger)))
)

// GutterOptions word each line's toggle, "%d" taking the line.
type GutterOptions struct {
	Toggle string
}

// Gutter shows code whose line numbers toggle breakpoints.
func Gutter(lang, code string, breakpoints *ui.Signal[[]int], o GutterOptions) ui.Element {
	if code == "" || breakpoints == nil {
		panic("code: Gutter needs code and breakpoints")
	}
	lines := linesOf(code)
	checked(func() {
		for _, b := range breakpoints.Get() {
			if b < 1 || b > len(lines) {
				panic(fmt.Sprintf("code: Gutter breakpoints must be lines from 1 to %d", len(lines)))
			}
		}
	})
	def(&o.Toggle, "Breakpoint on line %d")
	digits := float32(len(strconv.Itoa(len(lines))))
	stopBase := s.Of(fixed, down, s.Width(8*digits+24), s.Padding(0, 4))
	toks := tokenize(lang, lines)
	root := ui.Column().Style(surface, rounded(), s.PaddingY(kit.Space(2))).Role(ui.RoleGroup).Label(lang)
	toggle := func(n int) {
		now := breakpoints.Peek()
		if slices.Contains(now, n) {
			now = slices.DeleteFunc(slices.Clone(now), func(v int) bool { return v == n })
		} else {
			now = append(slices.Clone(now), n)
		}
		breakpoints.Set(now)
		root.SetChanged()
		kit.Log("Gutter", "breakpoints", "count", len(now))
	}
	return kit.Arrive(root, kit.From{Fade: 1}, 0).Children(func() {
		for i := range lines {
			n := i + 1
			on := func() bool { return slices.Contains(breakpoints.Get(), n) }
			ui.Row().BaseStyle(gutterBase).Style(fill, snappy, s.When(on, s.Background(s.Palette.Danger.Alpha(0.1)))).Children(func() {
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Toggle, n)).Checked(on)).BaseStyle(stopBase).Style(rounded()).Group()
				kit.OnClick(b, sound.Toggle, func() { toggle(n) }).Children(func() {
					ui.Row().BaseStyle(stopFace).Style(fill).Children(func() {
						ui.Box().BaseStyle(square(10)).Style(stopDot, s.When(on, stopOn))
						kit.Numeric(strconv.Itoa(n)).Style(mono, snappy, s.Grow(1), s.TextAlign(s.End), font(0.8),
							s.TextColor(s.Palette.TextMuted.Alpha(0.7)), s.When(on, s.TextColor(s.Palette.Danger)))
					})
				})
				codeLine(toks[i])
			})
		}
	})
}
