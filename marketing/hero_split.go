package marketing

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeroSplitOptions word the hero; Points list under the text.
type HeroSplitOptions struct {
	// Eyebrow follows; it shows above the title.
	Eyebrow func() string
	Points  []string
}

// HeroSplit is a hero with media beside; cue Tap.
func HeroSplit(title, text, act string, media *ui.Bitmap, onAct func(), o HeroSplitOptions) ui.Element {
	if blank(title) || blank(act) || media == nil || onAct == nil {
		panic(fmt.Sprintf("marketing: HeroSplit %q needs a title, an action and media", title))
	}
	unique("HeroSplit", o.Points)
	eyebrow := orZero(o.Eyebrow)
	return card().Style(clipped).Children(func() {
		ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(24), s.Padding(24)).Style(filled).Children(func() {
			ui.Column().BaseStyle(s.Gap(12)).Style(flexible, s.Basis(kit.Space(48))).Children(func() {
				ui.Show(func() bool { return eyebrow() != "" }, func() {
					kit.Arrive(say(eyebrow, 0.74, bold, accented, fullLine), rising, 0)
				})
				kit.Arrive(say(title, 1.5, bold, filled), kit.From{Y: 12, Fade: 1}, 60*time.Millisecond)
				if text != "" {
					mute(text, 0.88, filled)
				}
				ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() { heroPoints(o.Points) })
				ui.Box().BaseStyle(across, s.Padding(4, 0, 0, 0)).Style(filled).Children(func() {
					kit.OnClick(action(act, "arrow-right", true, 60).Style(fitting), sound.Tap, func() {
						kit.Log("HeroSplit", "action")
						onAct()
					})
				})
			})
			frame := ui.Box().Style(flexible, s.Basis(kit.Space(48)), s.AspectRatio(4.0/3), s.Radius(kit.Radius(1.5)), clipped,
				s.Background(s.Palette.SurfaceHover))
			kit.Arrive(frame, kit.From{X: 16, Scale: 0.96, Fade: 1}, 120*time.Millisecond).Children(func() { cover(always(media)) })
		})
	})
}

func heroPoints(points []string) {
	arrive := kit.Stagger()
	for _, p := range points {
		arrive(ui.Box().BaseStyle(across, s.Gap(8)).Style(filled)).Children(func() {
			ui.Box().BaseStyle(centered, s.Size(20, 20)).
				Style(kept, pill, s.Background(s.Palette.Success.Alpha(0.14)), s.TextColor(s.Palette.Success)).
				Children(func() { glyph("check", 12) })
			say(p, 0.82, flexible)
		})
	}
}
