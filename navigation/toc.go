package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TOCOptions tune a TOC.
type TOCOptions struct {
	// Title heads the list of headings.
	Title string
}

var (
	tocBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(16))
	tocNav  = s.Of(upward, s.NoShrink(true), s.Width(176), s.Gap(2))
	tocText = s.Padding(4, 10)
)

// TOC lists headings beside their sections; the marker follows scrolling.
func TOC(label string, headings []string, section func(title string), o TOCOptions) ui.Element {
	if label == "" || len(headings) == 0 || section == nil {
		panic(fmt.Sprintf("navigation: TOC %q needs headings and a section builder", label))
	}
	kit.Unique(headings, same, who("TOC", label))
	def(&o.Title, "On this page")
	st, slide := ui.NewScrollState(), slides()
	root := ui.Row().BaseStyle(tocBase).Label(label)
	return root.Children(func() {
		tops := sectioned(st, headings, section)
		active := ui.NewMemo(func() int { return reading(tops(), st.Y(), st.MaxY()) })
		ui.Column().BaseStyle(tocNav).FocusGroup(ui.Vertical).Children(func() {
			kit.Muted(o.Title).BaseStyle(tocText).Style(bold, s.FontSize(kit.Rem(0.75)))
			for i, h := range headings {
				on := func() bool { return active.Get() == i }
				b := kit.Press(ui.ButtonBase().Label(h).Checked(on).BaseStyle(sideTabBase).Style(fill, fgLook))
				kit.OnClick(b, sound.Tap, func() {
					st.ScrollTo(0, min(tops()[i], st.MaxY()), ui.Smooth)
					root.SetChanged()
					kit.Log("TOC", "jumped", "index", i)
				}).Children(func() {
					sideline(on, slide)
					ui.Text(h).BaseStyle(tocText).Style(single)
				})
			}
		})
	})
}

// reading is the section a scroll at y has reached.
func reading(tops []float32, y, end float32) int {
	if len(tops) > 1 && tops[len(tops)-1] == 0 {
		return 0
	}
	if end > 0 && y >= end-1 {
		return len(tops) - 1
	}
	at := 0
	for i, top := range tops {
		if top <= y+8 {
			at = i
		}
	}
	return at
}
