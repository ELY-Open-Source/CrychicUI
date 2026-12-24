package marketing

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LaunchCountdownOptions word the countdown; Units name days to seconds.
type LaunchCountdownOptions struct {
	Title, Text, Live string
	Units             [4]string
}

// LaunchCountdown counts down to a launch.
func LaunchCountdown(launch func() time.Time, o LaunchCountdownOptions) ui.Element {
	def(&o.Live, "We're live")
	for i, d := range [4]string{"Days", "Hours", "Minutes", "Seconds"} {
		def(&o.Units[i], d)
	}
	until := orZero(launch)
	secs := countdown(func() time.Time {
		at := until()
		if at.IsZero() {
			panic(fmt.Sprintf("marketing: LaunchCountdown %q needs a launch time", o.Title))
		}
		return at
	})
	format := formatter()
	two := func(of func(secs int64) int64) func() string {
		return func() string { return fmt.Sprintf("%02d", of(secs())) }
	}
	values := [4]func() string{
		func() string { return format(secs()/86400, 0) },
		two(func(n int64) int64 { return n / 3600 % 24 }),
		two(func(n int64) int64 { return n / 60 % 60 }),
		two(func(n int64) int64 { return n % 60 }),
	}
	return card(s.Gap(16), s.Padding(24, 20), s.Align(s.Center)).Role(ui.RoleGroup).Children(func() {
		kit.Arrive(tile("rocket", s.Palette.Accent, 12).Style(pill), kit.From{Y: 12, Scale: 0.7, Fade: 1}, 0)
		heading(always(o.Title), o.Text)
		ui.Show(func() bool { return secs() == 0 }, func() {
			live := ui.Box().BaseStyle(across, s.Gap(8), s.Padding(8, 16)).
				Style(pill, s.Background(s.Palette.Success.Alpha(0.14)), s.TextColor(s.Palette.Success))
			kit.Arrive(live, kit.From{Scale: 0.6, Fade: 1}, 0).Children(func() {
				glyph("circle-check", 18)
				say(o.Live, 1, bold, kept, line).BaseStyle(s.MaxWidth(240))
			})
		}, func() {
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(8)).Style(filled).Children(func() {
				for i, v := range values {
					cell := ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center), s.Padding(12, 4)).
						Style(flexible, s.Basis(0), s.Radius(kit.Radius(1)), s.Background(s.Palette.SurfaceHover))
					kit.Arrive(cell, rising, time.Duration(i)*70*time.Millisecond).Children(func() {
						kit.Numeric(v).Style(rem(1.6), bold, midText, line)
						mute(o.Units[i], 0.7, midText, line)
					})
				}
			})
		})
	})
}
