package content

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StickyNoteOptions dress a note; zero Tilt leans -2 degrees.
type StickyNoteOptions struct {
	Author string
	Tint   int
	Tilt   float32
}

var (
	noteBase = s.Of(s.Width(224), s.MinHeight(176), s.Gap(12), s.Padding(20, 16, 16, 16))
	tapeBase = s.Of(s.Size(56, s.Px(12)), s.Margin(-26, 0, 0, 0))
	tapeLook = s.Of(s.AlignSelf(s.Center), s.Background(s.Palette.Background.Alpha(0.6)), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border.Alpha(0.4)))
)

// StickyNote is a tinted paper note set at a tilt.
func StickyNote(text string, o StickyNoteOptions) ui.Element {
	if o.Tilt == 0 {
		o.Tilt = -2
	}
	if blank(text) || o.Tint < 0 || o.Tint > 3 || math.IsNaN(float64(o.Tilt)) || o.Tilt < -8 || o.Tilt > 8 {
		panic(fmt.Sprintf("content: StickyNote %q needs text, tint 0 to 3 and tilt -8 to 8", text))
	}
	ink := [4]s.Color{s.Palette.Warning, s.Palette.Success, s.Palette.Accent, s.Palette.Danger}[o.Tint]
	root := ui.Column().BaseStyle(noteBase).Style(rounded(0.5), s.Background(mixed(s.Palette.Background, ink, 0.22)), s.Rotate(o.Tilt),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: s.Palette.Text.Alpha(0.1)})).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Scale: 0.9, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(tapeBase).Style(tapeLook, s.Radius(kit.Space(0.5)))
		say(text, 0.9, filled, s.Grow(1), s.TextColor(s.Palette.Text), s.LineHeight(1.5))
		if o.Author != "" {
			say(o.Author, 0.72, bold, fullLine, s.TextColor(s.Palette.Text.Alpha(0.6)), s.TextAlign(s.End))
		}
	})
}
