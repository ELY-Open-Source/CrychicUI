package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	underlineBase = s.Height(2)
	underlineLook = s.Of(over, s.InsetStart(0), s.Bottom(0), s.Background(s.Palette.Accent),
		s.Width(s.Percent(0)), s.GroupHover(s.Width(s.Percent(100))),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Width: true}))
)

// UnderlineGrow grows an underline under text while hovered.
func UnderlineGrow[V ui.StringValue](text V) ui.Element {
	read := words(text, "motion: UnderlineGrow needs text")
	return ui.Box().BaseStyle(s.Padding(0, 0, 4, 0)).Style(s.AlignSelf(s.Start)).Group().Children(func() {
		ui.Text(read)
		ui.Box().BaseStyle(underlineBase).Style(underlineLook, s.Radius(kit.Space(0.25)))
	})
}
