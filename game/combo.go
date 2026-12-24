package game

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ComboOptions word the counter; Times takes the count.
type ComboOptions struct{ Label, Times, Best, Lost string }

// Combo shows a bouncing count; losing it shows a note.
func Combo[V ui.FloatValue](count V, o ComboOptions) ui.Element {
	read, given := whole(count), o.Label
	now := ui.NewMemo(func() int {
		n := read()
		if n < 0 {
			panic(fmt.Sprintf("game: Combo %q count %d is negative", given, n))
		}
		return n
	})
	def(&o.Label, "Combo")
	def(&o.Times, "×%d")
	def(&o.Best, "Best %d")
	def(&o.Lost, "Combo lost")
	ink := func() s.Color {
		switch n := now.Get(); {
		case n >= 10:
			return s.Palette.Danger
		case n >= 5:
			return s.Palette.Warning
		}
		return s.Palette.Accent
	}
	best, gone := ui.NewSignal(0), ui.NewSignal(false)
	size, bump := bounce(1.3)
	shake, aside := ui.NewAnimated(0, ui.Bouncy), kit.Space(2)
	calm, hide := timer(), timer()
	made := false
	ui.Watch(now.Get, func(n, last int) {
		if made && n > last {
			bump()
		}
		gone.Set(made && n == 0)
		if gone.Peek() {
			// A brief push off center, then the spring shakes back.
			shake.Set(ui.Untrack(aside))
			calm(80*time.Millisecond, func() { shake.Set(0) })
			hide(1500*time.Millisecond, func() { gone.Set(false) })
		}
		best.Set(max(best.Peek(), n))
		made = true
	})
	root := card(across, s.Gap(16), s.Padding(16)).Role(ui.RoleStatus).Label(o.Label)
	return root.Children(func() {
		ui.DynamicOn(either(func() bool { return now.Get() >= 10 }, "flame", "zap"), func(mark string) {
			turnIn(tile(mark, ink, 12), 0.6, -20, 0)
		})
		ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
			kit.Muted(o.Label).Style(rem(0.75), bold)
			kit.Numeric(func() string { return fmt.Sprintf(o.Times, now.Get()) }).
				Style(rem(2), bold, kept, eased, s.TextColor(ink), ui.LivePose(ui.AnimatedPose{Scale: size}))
		})
		ui.Column().BaseStyle(s.Gap(4), s.Align(s.End)).Style(kept).Children(func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Best, best.Get()) }, s.Palette.Warning)
			shown(kit.Chip(o.Lost, s.Palette.Danger).Style(ui.LivePose(ui.AnimatedPose{X: shake})), gone.Get)
		})
	})
}
