package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var calloutBase = s.Of(s.Gap(4), s.Padding(12, 16), s.PaddingStart(20))

// Callout is a tinted box whose left border grows in.
func Callout(tone Tone, title string, content func()) ui.Element {
	if content == nil {
		panic("feedback: Callout needs content")
	}
	c := ui.Current()
	col, _ := look(tone)
	root := ui.Column().BaseStyle(calloutBase).Style(filled, s.Radius(kit.Radius(1)), s.Background(col.Alpha(0.06)))
	return root.Children(func() {
		grown := ui.Keyframes(grow)
		ui.Box().BaseStyle(s.Width(4)).Style(lane, s.Background(col), s.Origin(0.5, 0),
			s.Dynamic(func() s.Attr { return s.Radius(c.Theme().Radius, 0, 0, c.Theme().Radius) }),
			// A pose reads a zero scale as none given.
			ui.LivePose(func() s.Transform { return s.Transform{ScaleY: max(grown.Get(), 0.001)} }))
		if title != "" {
			ui.Text(title).Style(bold, s.TextColor(mix(s.Palette.Text, col, 0.3)))
		}
		content()
	})
}
