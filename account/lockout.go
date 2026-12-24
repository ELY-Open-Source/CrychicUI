package account

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LockoutOptions word the card.
type LockoutOptions struct{ Title, Note, Wait, Ready string }

// Lockout counts down a sign-in lock from from to until.
func Lockout(from, until time.Time, o LockoutOptions) ui.Element {
	if !until.After(from) || until.Unix() <= from.Unix() {
		panic(fmt.Sprintf("account: Lockout %q needs until at least a second after from", o.Title))
	}
	def(&o.Title, "Too many attempts")
	def(&o.Note, "For your security, sign-in is paused.")
	def(&o.Wait, "Try again in")
	def(&o.Ready, "You can try again now")
	now := ticking(func(now time.Time) time.Duration {
		left := until.Sub(now)
		if left <= 0 {
			return 0
		}
		part := time.Duration((until.Nanosecond() - now.Nanosecond() + 1e9) % 1e9)
		if part == 0 {
			part = time.Second
		}
		return min(left, part+time.Millisecond)
	})
	secs := ui.NewMemo(func() int64 { return secondsTo(until, now.Get()) })
	locked := func() bool { return secs.Get() > 0 }
	return card(s.Align(s.Center), s.Gap(16), s.Padding(24, 20)).Role(ui.RoleStatus).Children(func() {
		ui.DynamicOn(locked, func(locked bool) {
			ink, mark := s.Palette.Danger, "lock"
			if !locked {
				ink, mark = s.Palette.Success, "lock-open"
			}
			kit.Arrive(disc(16, 0.1, ink), kit.From{Scale: 0.6, Fade: 1}, 0).Children(func() { glyph(mark, 28) })
		})
		ui.Text(o.Title).Style(size(1.1), bold, center)
		kit.Muted(o.Note).Style(size(0.85), center)
		ui.Show(locked, func() {
			ui.Column().BaseStyle(s.Gap(8), s.Align(s.Center)).Style(filled).Children(func() {
				kit.Muted(o.Wait).Style(size(0.78))
				kit.Numeric(func() string { return clock(secs.Get()) }).Style(size(1.8), bold, mono, kept)
				total := float64(until.Unix() - from.Unix())
				meter(func() float32 { return float32(float64(secs.Get()) / total) }, always(s.Palette.Danger))
			})
		}, func() { note("circle-check", o.Ready, s.Palette.Success) })
	})
}

// secondsTo rounds up; Sub saturates past 292 years.
func secondsTo(until, now time.Time) int64 {
	secs := until.Unix() - now.Unix()
	if until.Nanosecond() > now.Nanosecond() {
		secs++
	}
	return max(0, secs)
}

// clock writes seconds as mm:ss, with hours if any.
func clock(secs int64) string {
	if secs >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", secs/3600, secs/60%60, secs%60)
	}
	return fmt.Sprintf("%02d:%02d", secs/60%60, secs%60)
}
