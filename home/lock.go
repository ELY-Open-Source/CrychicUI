package home

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LockOptions set the hold; Lock and Unlock take names.
type LockOptions struct {
	Hold                                               time.Duration
	Locked, Unlocked, Lock, Unlock, HoldLock, HoldOpen string
}

var (
	lockBase = s.Of(s.Gap(12), s.Padding(20, 16), s.Align(s.Center))
	boltBase = s.Of(row, s.Justify(s.Center), s.Size(88, 88))
)

// Lock locks and unlocks after a held press; cue Success.
func Lock(name string, locked *ui.Signal[bool], o LockOptions) ui.Element {
	if o.Hold == 0 {
		o.Hold = 600 * time.Millisecond
	}
	if strings.TrimSpace(name) == "" || locked == nil || o.Hold < 100*time.Millisecond || o.Hold > 5*time.Second {
		panic(fmt.Sprintf("home: Lock %q needs a locked state and a hold of 0.1 to 5 s", name))
	}
	def(&o.Locked, "Locked")
	def(&o.Unlocked, "Unlocked")
	def(&o.Lock, "Lock %s")
	def(&o.Unlock, "Unlock %s")
	def(&o.HoldLock, "Hold to lock")
	def(&o.HoldOpen, "Hold to unlock")
	root := card(lockBase).Role(ui.RoleGroup)
	return root.Children(func() {
		word(name, 0.92).Style(bold)
		bolt(pick(locked.Get, fmt.Sprintf(o.Unlock, name), fmt.Sprintf(o.Lock, name)), locked, o.Hold, func() {
			locked.Set(!locked.Peek())
			root.SetChanged()
			sound.Play(sound.Success)
			kit.Log("Lock", "turned", "locked", locked.Peek())
		})
		ui.Column().BaseStyle(s.Align(s.Center), s.Gap(2)).Children(func() {
			said(locked.Get, 1, func(on bool) (string, s.Color) {
				if on {
					return o.Locked, s.Palette.Success
				}
				return o.Unlocked, s.Palette.Warning
			})
			word(pick(locked.Get, o.HoldOpen, o.HoldLock), 0.72).Style(muted)
		})
	})
}

// bolt is the button; one held press turns it once.
func bolt(label func() string, locked *ui.Signal[bool], hold time.Duration, turn func()) {
	c := ui.Current()
	ink := pick(locked.Get, s.Palette.Success, s.Palette.Warning)
	charge := ui.NewAnimated(0, ui.Animation{})
	// waiting lasts from a press until it turns or slips.
	waiting, cancel := false, func() {}
	end := func() {
		cancel()
		waiting = false
		// Set would drop the charge at once; Play drains it.
		charge.Play([]ui.Keyframe{{}, {At: 200 * time.Millisecond, Ease: ui.EaseOut}})
	}
	ui.OnCleanup(func() { cancel() })
	b := kit.Press(ui.ButtonBase().BaseStyle(boltBase).Label(label).Style(kept, pill, s.TextColor(ink), s.Dynamic(func() s.Attr {
		return s.Of(s.Background(ink().Alpha(0.1)), s.Hover(s.Background(ink().Alpha(0.172))))
	})))
	b.OnPointer(func(e ui.PointerEvent) {
		if e.Button != 0 {
			return
		}
		box := b.LayoutBounds()
		switch {
		case e.Kind == ui.PointerPress:
			waiting = true
			charge.Play([]ui.Keyframe{{}, {At: hold, Value: 1}})
			cancel = c.After(hold, func() {
				end()
				turn()
			})
		case waiting && (e.Kind != ui.PointerMove || !(ui.Rect{W: box.W, H: box.H}).Contains(ui.Point{X: e.X, Y: e.Y})):
			end()
		}
	})
	b.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		w := r.W / 22
		cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
		col := s.Palette.Warning
		if locked.Peek() {
			col = s.Palette.Success
		}
		p.StrokePath(ring(cx, cy, rr), w, col.Alpha(0.25))
		if k := charge.Peek(); k > 0.01 {
			p.StrokePath(arc(cx, cy, rr, 0, 360*k), w, col)
		}
	}))
	repaint(b, locked.Get)
	repaint(b, charge.Get)
	b.Children(func() {
		ui.DynamicOn(pick(locked.Get, "lock", "lock-open"), func(mark string) {
			glyph(mark, kit.Space(7.92)).Style(swing())
		})
	})
}

// swing turns a new glyph in; kit.From has no angle.
func swing() s.Attr {
	ease := func(from, to float32, fade bool) *ui.Animated {
		return ui.Keyframes([]ui.Keyframe{{Value: from}, {At: 200 * time.Millisecond, Value: to, Ease: ui.EaseOut}},
			ui.KeyframeOptions{NonMotion: fade})
	}
	return s.Of(ui.LivePose(ui.AnimatedPose{Scale: ease(0.5, 1, false), Rotate: ease(-20, 0, false)}), ui.LiveOpacity(ease(0, 1, true)))
}
