package marketing

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Metric is one headline result.
type Metric struct{ ID, Value, Label string }

// Case is a customer story.
type Case struct {
	Company, Icon, Quote, Name, Role string
	Photo                            *ui.Bitmap
	// Cover follows; nil hides the band.
	Cover   func() *ui.Bitmap
	Metrics []Metric
}

// CaseStudyOptions word the card; Read labels the action.
type CaseStudyOptions struct{ Read string }

var metricLook = s.Of(flexible, s.Basis(0), s.BorderWidth(0, 0, 0, 2), s.BorderColor(s.Palette.Accent.Alpha(0.5)))

// CaseStudy is a customer story card; cue Tap.
func CaseStudy(cs Case, onRead func(), o CaseStudyOptions) ui.Element {
	def(&o.Read, "Read the story")
	if blank(cs.Company) || blank(cs.Icon) || blank(cs.Quote) || blank(cs.Name) || len(cs.Metrics) == 0 || len(cs.Metrics) > 4 {
		panic(fmt.Sprintf("marketing: CaseStudy %q needs an icon, a quote, a name and 1 to 4 metrics", cs.Company))
	}
	for _, m := range cs.Metrics {
		if blank(m.Value) || blank(m.Label) {
			panic(fmt.Sprintf("marketing: CaseStudy %q metric needs a value and a label", cs.Company))
		}
	}
	kit.Unique(cs.Metrics, func(m Metric) string { return m.ID }, fmt.Sprintf("marketing: CaseStudy %q", cs.Company))
	need("CaseStudy", cs.Company, "onRead", onRead)
	band := orZero(cs.Cover)
	return card().Style(clipped).Role(ui.RoleGroup).Children(func() {
		ui.Show(func() bool { return band() != nil }, func() {
			ui.Box().Style(filled, s.AspectRatio(2.4), clipped, s.Background(s.Palette.SurfaceHover)).Children(func() {
				zoom := ui.Keyframes([]ui.Keyframe{{Value: 1.08}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
				cover(band).Style(ui.LivePose(ui.AnimatedPose{Scale: zoom}))
			})
		})
		ui.Column().BaseStyle(s.Gap(16), s.Padding(20)).Style(filled).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(10)).Style(filled).Children(func() {
				tile(cs.Icon, s.Palette.Accent, 9)
				say(cs.Company, 1, bold, restLine)
			})
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(12)).Style(filled).Children(func() {
				arrive := kit.Stagger()
				for _, m := range cs.Metrics {
					arrive(ui.Column().BaseStyle(s.Gap(2), s.Padding(0, 0, 0, 12)).Style(metricLook)).Children(func() {
						say(m.Value, 1.4, bold, accented, fullLine)
						mute(m.Label, 0.74, filled)
					})
				}
			})
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(8)).Style(filled).Children(func() {
				glyph("quote", 18).Style(s.AlignSelf(s.Start), s.TextColor(s.Palette.Accent.Alpha(0.6)))
				say(cs.Quote, 0.9, flexible)
			})
			ui.Box().BaseStyle(apart, s.Wrap(true), s.Gap(12)).Style(filled).Children(func() {
				ui.Box().BaseStyle(across, s.Gap(10)).Style(flexible).Children(func() {
					avatar(always(cs.Name), always(cs.Photo), 9)
					ui.Column().BaseStyle(s.Gap(1)).Style(flexible).Children(func() {
						say(cs.Name, 0.84, bold, fullLine)
						if cs.Role != "" {
							mute(cs.Role, 0.72, fullLine)
						}
					})
				})
				kit.OnClick(action(o.Read, "arrow-right", false, 60), sound.Tap, func() {
					kit.Log("CaseStudy", "read")
					onRead()
				})
			})
		})
	})
}
