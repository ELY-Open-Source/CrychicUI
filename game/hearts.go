package game

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeartsOptions word the row; Label takes lives and max.
type HeartsOptions struct{ Label string }

// Hearts shows lives; a lost heart breaks apart.
func Hearts[L, M ui.FloatValue](lives L, most M, o HeartsOptions) ui.Element {
	type count struct{ lives, most int }
	readLives, readMost := whole(lives), whole(most)
	now := ui.NewMemo(func() count {
		v := count{readLives(), readMost()}
		if v.most < 1 || v.most > 20 || v.lives < 0 || v.lives > v.most {
			panic(fmt.Sprintf("game: Hearts needs 1 to 20 hearts and 0 <= lives <= max, got %d of %d", v.lives, v.most))
		}
		return v
	})
	def(&o.Label, "%d of %d lives")
	label := func() string { return fmt.Sprintf(o.Label, now.Get().lives, now.Get().most) }
	root := ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(4)).Role(ui.RoleMeter).Label(label).
		Range(0, 1, func() float64 { return float64(now.Get().lives) / float64(now.Get().most) }).Value(label)
	type place struct {
		at    int
		alive bool
	}
	// Hearts built with the row appear still.
	settled := false
	root.Children(func() {
		ui.For(func() []place {
			all := make([]place, now.Get().most)
			for i := range all {
				all[i] = place{i, i < now.Get().lives}
			}
			return all
		}, same, func(p place) {
			h := ui.Box().BaseStyle(s.Size(36)).Style(kept)
			if p.alive {
				wholeHeart(h)
			} else {
				brokenHeart(h, settled)
			}
			if p.alive && settled {
				kit.Arrive(h, kit.From{Scale: 0.3, Fade: 1}, 0)
			}
		})
	})
	settled = true
	return root
}

func wholeHeart(h ui.Element) {
	h.Draw(func(p *ui.Painter, r ui.Rect) {
		b := body(r)
		p.FillPath(heart(b), s.Palette.Danger)
		p.FillPath(ring(b.X+b.W*0.32, b.Y+b.H*0.32, b.W*0.08), s.Palette.Background.Alpha(0.5))
	})
}

// brokenHeart is an empty heart; breaking, two halves drop off.
func brokenHeart(h ui.Element, breaking bool) {
	split := ui.NewAnimated(1, ui.Animation{})
	if breaking {
		split = ui.Keyframes([]ui.Keyframe{{}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	}
	repaint(h, split.Get)
	h.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		b, k := body(r), split.Peek()
		p.StrokePath(heart(b), p.Theme().Space(0.375), s.Palette.TextMuted.Alpha(0.5))
		if k >= 1 {
			return
		}
		// Two halves part and drop within the box margin.
		fade := s.Palette.Danger.Alpha(1 - k)
		drop := (r.Y + r.H - b.Y - b.H) * k
		gap := (b.X - r.X) * k
		p.Clip(ui.Rect{X: b.X - gap, Y: b.Y + drop, W: b.W / 2, H: b.H}, 0, func() {
			p.FillPath(heart(ui.Rect{X: b.X - gap, Y: b.Y + drop, W: b.W, H: b.H}), fade)
		})
		p.Clip(ui.Rect{X: b.X + b.W/2 + gap, Y: b.Y + drop, W: b.W / 2, H: b.H}, 0, func() {
			p.FillPath(heart(ui.Rect{X: b.X + gap, Y: b.Y + drop, W: b.W, H: b.H}), fade)
		})
	}))
}

// body is the heart's rect, leaving room for a break.
func body(r ui.Rect) ui.Rect {
	return ui.Rect{X: r.X + r.W*0.14, Y: r.Y + r.H*0.04, W: r.W * 0.72, H: r.H * 0.72}
}
