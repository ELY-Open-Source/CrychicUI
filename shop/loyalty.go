package shop

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoyaltyOptions word the card; Next takes the points still needed.
type LoyaltyOptions struct {
	Next string
	// NextTier follows; nil or empty names none.
	NextTier    func() string
	Top, Points string
}

// Loyalty shows points, the tier and progress to the next.
func Loyalty[T ui.StringValue](points func() int, tier T, next func() int, o LoyaltyOptions) ui.Element {
	const text = "shop: Loyalty tier %q needs points and next at zero or more"
	name := str(tier)
	if name == nil {
		panic(fmt.Sprintf(text, ""))
	}
	if points == nil || next == nil {
		panic(fmt.Sprintf(text, ui.Untrack(name)))
	}
	def(&o.Next, "%d points to the next tier")
	def(&o.Top, "Top tier reached")
	def(&o.Points, "points")
	type standing struct {
		tier         string
		points, next int
	}
	now := valid(func() standing { return standing{name(), points(), next()} }, func(v standing) {
		if v.points < 0 || v.tier == "" || v.next < 0 {
			panic(fmt.Sprintf(text, v.tier))
		}
	})
	root := card(8, s.Gap(12), s.Padding(12)).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Row().BaseStyle(row, s.Gap(10)).Style(filled).Children(func() {
			tile(10, pill, s.Background(s.Palette.Warning.Alpha(0.15)), s.TextColor(s.Palette.Warning)).Children(func() {
				tilt := ui.Keyframes([]ui.Keyframe{{Value: -12}, {At: 600 * time.Millisecond, Ease: ui.EaseOut}})
				glyph("crown", 18).Style(ui.LivePose(ui.AnimatedPose{Rotate: tilt}))
			})
			ui.Text(func() string { return now().tier }).Style(bold, size(1.05), rest, s.SingleLine(true))
			ui.Column().Style(kept, s.Align(s.End)).Children(func() {
				kit.Numeric(func() string { return fmt.Sprint(now().points) }).Style(bold, size(1.4))
				kit.Muted(o.Points).Style(size(0.7))
			})
		})
		at := ui.AnimateTo(func() float32 {
			v := now()
			if v.next == 0 {
				return 1
			}
			return float32(float64(v.points) / (float64(v.points) + float64(v.next)))
		}, ui.Smooth)
		fills(ui.Box().BaseStyle(s.Height(8)).Style(filled, pill, s.Background(s.Palette.Surface)), at, true, inked(s.Palette.Warning))
		ui.Row().BaseStyle(topRow, s.Gap(8)).Style(filled, s.Align(s.Center)).Children(func() {
			kit.Muted(func() string {
				if now().next == 0 {
					return o.Top
				}
				return fmt.Sprintf(o.Next, now().next)
			}).Style(size(0.75), rest)
			if o.NextTier != nil {
				ui.Text(o.NextTier).Style(size(0.75), bold, kept).Hidden(func() bool { return now().next == 0 || o.NextTier() == "" })
			}
		})
	})
}
