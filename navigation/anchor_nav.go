package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	anchorBase = s.Of(upward, s.Gap(8))
	anchorRow  = s.Of(across, s.Gap(4))
	anchorLink = s.Of(line, s.Padding(4, 8))
	anchorLook = s.Of(round, muted, s.Background(s.Palette.Surface.Alpha(0)), s.Hover(s.Background(s.Palette.Surface), accent))
)

// AnchorNav is section links that scroll to their sections below.
func AnchorNav(label string, sections []string, section func(title string)) ui.Element {
	if label == "" || len(sections) == 0 || section == nil {
		panic(fmt.Sprintf("navigation: AnchorNav %q needs sections and a section builder", label))
	}
	kit.Unique(sections, same, who("AnchorNav", label))
	st := ui.NewScrollState()
	var tops func() []float32
	root := ui.Column().BaseStyle(anchorBase).Label(label)
	return root.Children(func() {
		ui.Row().BaseStyle(anchorRow).FocusGroup(ui.Horizontal).Children(func() {
			for i, title := range sections {
				b := kit.Press(ui.ButtonBase().Label(title).BaseStyle(anchorLink).Style(anchorLook))
				kit.OnClick(b, sound.Tap, func() {
					st.ScrollTo(0, min(tops()[i], st.MaxY()), ui.Smooth)
					root.SetChanged()
					kit.Log("AnchorNav", "jumped", "index", i)
				}).Children(func() { ui.Text(title).Style(single) })
			}
		})
		tops = sectioned(st, sections, section)
	})
}
