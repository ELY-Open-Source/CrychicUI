package marketing

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Showcase is one feature told beside its media.
type Showcase struct {
	ID, Eyebrow, Title, Text string
	Points                   []string
	Media                    *ui.Bitmap
}

// FeatureRowOptions word the section.
type FeatureRowOptions struct{ Title, Text string }

// FeatureRow sets text beside media, sides alternating.
func FeatureRow(rows []Showcase, o FeatureRowOptions) ui.Element {
	if len(rows) == 0 {
		panic(fmt.Sprintf("marketing: FeatureRow %q needs rows", o.Title))
	}
	for _, r := range rows {
		if r.Media == nil {
			panic(fmt.Sprintf("marketing: FeatureRow row %q needs media", r.Title))
		}
		unique("FeatureRow", r.Points)
	}
	distinct("FeatureRow", o.Title, rows, func(r Showcase) string { return r.Title }, func(r Showcase) string { return r.ID })
	return section(24).Children(func() {
		heading(always(o.Title), o.Text)
		arrive := kit.Stagger()
		for i, r := range rows {
			arrive(ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(20)).Style(filled)).Children(func() {
				if i%2 == 1 {
					showcaseMedia(r.Media)
				}
				showcaseText(r)
				if i%2 == 0 {
					showcaseMedia(r.Media)
				}
			})
		}
	})
}

func showcaseMedia(media *ui.Bitmap) {
	frame := ui.Box().Style(flexible, s.Basis(kit.Space(50)), s.AspectRatio(16.0/10), s.Radius(kit.Radius(1.5)), clipped,
		s.Background(s.Palette.SurfaceHover))
	kit.Lift(frame).Children(func() { cover(always(media)) })
}

func showcaseText(r Showcase) {
	ui.Column().BaseStyle(s.Gap(8)).Style(flexible, s.Basis(kit.Space(50))).Children(func() {
		if r.Eyebrow != "" {
			say(r.Eyebrow, 0.72, bold, accented, fullLine)
		}
		say(r.Title, 1.1, bold, filled)
		mute(r.Text, 0.84, filled)
		for _, p := range r.Points {
			ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
				glyph("check", 14).Style(s.TextColor(s.Palette.Success))
				say(p, 0.8, flexible)
			})
		}
	})
}
