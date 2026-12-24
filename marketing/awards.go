package marketing

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Award is one badge; Icon defaults to an award ribbon.
type Award struct{ ID, Title, Org, Year, Icon string }

// AwardsOptions word the row.
type AwardsOptions struct{ Title string }

var (
	awardBase = s.Of(s.Width(128), s.Gap(6), s.Align(s.Center))
	awardLook = s.Of(kept, pill, s.BorderWidth(2), s.BorderColor(s.Palette.Warning.Alpha(0.4)),
		s.Background(s.Palette.Warning.Alpha(0.12)), s.TextColor(s.Palette.Warning))
)

// Awards is a row of award badges.
func Awards(awards []Award, o AwardsOptions) ui.Element {
	if len(awards) == 0 {
		panic(fmt.Sprintf("marketing: Awards %q needs awards", o.Title))
	}
	distinct("Awards", o.Title, awards, func(a Award) string { return a.Title }, func(a Award) string { return a.ID })
	return section(16).Children(func() {
		heading(always(o.Title), "")
		ui.Box().BaseStyle(wrapping, s.Gap(16), s.Justify(s.Center)).Style(filled).Children(func() {
			for i, a := range awards {
				def(&a.Icon, "award")
				delay := time.Duration(i) * 80 * time.Millisecond
				kit.Arrive(ui.Column().BaseStyle(awardBase), kit.From{Fade: 1}, delay).Style(swing(delay)).Children(func() {
					ui.Box().BaseStyle(centered, s.Size(56, 56)).Style(awardLook).Children(func() { glyph(a.Icon, 26) })
					say(a.Title, 0.8, bold, midText)
					if a.Org != "" {
						mute(a.Org, 0.7, midText)
					}
					if a.Year != "" {
						say(a.Year, 0.7, bold, kept, s.TextColor(s.Palette.Warning))
					}
				})
			}
		})
	})
}

// swing turns and grows a badge upright.
func swing(delay time.Duration) s.Attr {
	settle := func(from, to float32) *ui.Animated {
		return ui.Keyframes([]ui.Keyframe{{Value: from}, {At: 200 * time.Millisecond, Value: to, Ease: ui.EaseOut}},
			ui.KeyframeOptions{Delay: delay})
	}
	return ui.LivePose(ui.AnimatedPose{Scale: settle(0.6, 1), Rotate: settle(-12, 0)})
}
