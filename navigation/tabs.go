package navigation

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tabs checks a tab component's names and active one.
func tabs(component, label string, names []string, active *ui.Signal[string]) {
	bad := fmt.Sprintf("navigation: %s needs a label, tabs and an active index", component)
	if label == "" || len(names) == 0 || active == nil {
		panic(bad)
	}
	kit.Unique(names, same, who(component, label))
	oneOf(bad, names, active)
}

// tabRow makes tabs over ids that choose active.
func tabRow(component, label string, ids []string, active *ui.Signal[string]) *ui.TabsParts {
	at := ui.NewSignal(slices.Index(ids, active.Peek()))
	ui.Watch(active.Get, func(id, _ string) { at.Set(slices.Index(ids, id)) })
	parts := ui.TabsBase(at)
	kit.OnChange(parts.List.Label(label), sound.Select).OnChange(func() {
		active.Set(ids[at.Peek()])
		kit.Log(component, "picked", "index", at.Peek())
	})
	return parts
}

var (
	tabsBase  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.NoShrink(true), s.Gap(4))
	underBase = s.Of(line, s.Padding(8, 12, 0, 12))
	underBody = s.Of(upward, s.Gap(6))
	underHead = s.Of(across, s.Gap(6))
	fgLook    = s.Of(muted, s.Hover(s.TextColor(s.Palette.Text)), s.Checked(s.TextColor(s.Palette.Text)))
	stroke    = s.Of(cover, round, s.Background(s.Palette.Accent))
)

// underlined styles one tab; extra, if set, follows the name.
func underlined(tab ui.Element, name string, on func() bool, slide s.Attr, extra func()) ui.Element {
	return tab.Label(name).BaseStyle(underBase).Style(snappy, fgLook).Children(func() {
		ui.Column().BaseStyle(underBody).Children(func() {
			ui.Row().BaseStyle(underHead).Children(func() {
				ui.Text(name).Style(single)
				if extra != nil {
					extra()
				}
			})
			underline(on, slide)
		})
	})
}

// underline is a line's room; the line slides in.
func underline(on func() bool, slide s.Attr) {
	ui.Box().Style(s.Height(2)).Children(func() {
		ui.Show(on, func() { ui.Box().Style(stroke, slide) })
	})
}

// sideline is a bar's room, two DIP wide.
func sideline(on func() bool, slide s.Attr) {
	ui.Box().Style(s.Width(2), s.NoShrink(true)).Children(func() {
		ui.Show(on, func() { ui.Box().Style(stroke, slide) })
	})
}
