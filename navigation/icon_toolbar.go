package navigation

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var toolsBase = s.Of(across, s.Gap(4), s.Padding(4))

// IconToolbar is groups of icon buttons with tooltips.
func IconToolbar(label string, groups [][]NavItem, onUse func(id string)) ui.Element {
	if label == "" || len(groups) == 0 || onUse == nil {
		panic(fmt.Sprintf("navigation: IconToolbar %q needs groups and a used pointer", label))
	}
	for g, tools := range groups {
		if len(tools) == 0 {
			panic(fmt.Sprintf("navigation: IconToolbar %q group %d is empty", label, g))
		}
		for _, tool := range tools {
			if tool.Label == "" {
				panic(fmt.Sprintf("navigation: IconToolbar %q tools need labels", label))
			}
			icon.Must(tool.Icon)
		}
	}
	kit.Unique(slices.Concat(groups...), navID, who("IconToolbar", label))
	root := ui.Row().BaseStyle(toolsBase).Style(start, framed, s.Background(s.Palette.Surface), s.Radius(kit.Radius(1)))
	return root.FocusGroup(ui.Horizontal).Label(label).Children(func() {
		for g, tools := range groups {
			if g > 0 {
				ui.Box().Style(s.Width(1), s.Height(kit.Space(5)), s.Background(s.Palette.Border))
			}
			for i, tool := range tools {
				b := ui.ButtonBase().Label(tool.Label).Tooltip(tool.Label).BaseStyle(iconBox).Style(hovers, s.Radius(kit.Radius(1)))
				kit.OnClick(kit.Press(b), sound.Tap, func() {
					onUse(tool.ID)
					kit.Log("IconToolbar", "used", "group", g, "index", i)
				}).Children(func() { glyph(tool.Icon) })
			}
		}
	})
}
