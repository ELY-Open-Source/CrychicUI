package content

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocCrumbs is a doc page's path, current part last.
func DocCrumbs(path []string) ui.Element {
	if len(path) == 0 {
		panic("content: DocCrumbs needs a path")
	}
	for _, p := range path {
		if blank(p) {
			panic("content: DocCrumbs has a blank part")
		}
	}
	root := ui.Box().BaseStyle(across, wraps, s.Gap(4)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		glyph("book-open", 14).Style(muted)
		arrive := kit.Stagger()
		for i, p := range path {
			look := muted
			if i == len(path)-1 {
				look = s.Of(bold, s.TextColor(s.Palette.Text))
			}
			arrive(ui.Box().BaseStyle(across, s.Gap(4)).Style(s.MinWidth(0))).Children(func() {
				glyph("chevron-right", 12).Style(s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
				say(p, 0.78, line, s.MinWidth(0), look).BaseStyle(s.MaxWidth(160))
			})
		}
	})
}
