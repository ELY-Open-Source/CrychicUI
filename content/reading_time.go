package content

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReadingTimeOptions set the pace and copy; zero WPM is 230.
type ReadingTimeOptions struct {
	WPM int
	// Progress follows the share read; above 0 shows Left.
	Progress   func() float64
	Read, Left string
}

var timeBase = s.Of(across, s.Gap(8), s.Padding(4, 12, 4, 4))

// ReadingTime shows the minutes a text takes to read.
func ReadingTime[V ui.FloatValue](words V, o ReadingTimeOptions) ui.Element {
	def(&o.Read, "%d min read")
	def(&o.Left, "%d min left")
	if o.WPM == 0 {
		o.WPM = 230
	}
	count := whole(words)
	// pace is the minutes in all and the share read.
	type pace struct {
		mins int
		read float64
	}
	now := ui.NewMemo(func() pace {
		n, p := count(), 0.0
		if o.Progress != nil {
			p = o.Progress()
		}
		if n < 0 || n > 10_000_000 || o.WPM < 50 || o.WPM > 1000 || !(p >= 0 && p <= 1) {
			panic(fmt.Sprintf("content: ReadingTime needs 0 to 10M words, 50 to 1000 wpm and progress 0 to 1, got %d, %d, %v", n, o.WPM, p))
		}
		return pace{max(1, (n+o.WPM-1)/o.WPM), p}
	})
	started := func() bool { return now.Get().read > 0 }
	c := ui.Current()
	root := ui.Box().BaseStyle(across).Style(filled).Role(ui.RoleStatus)
	seen := root.Size()
	// Texts share what the gauge, padding and dot leave.
	room := s.MaxWidth(func() float32 {
		t, w := c.Theme(), seen.Get().Width
		fits := t.Space(40)
		if w > 0 {
			fits = max(t.Space(6), w-t.Space(14))
		}
		if started() {
			fits /= 2
		}
		return fits
	})
	return root.Children(func() {
		ui.Box().BaseStyle(timeBase).Style(pill, s.MinWidth(0), s.Background(s.Palette.SurfaceHover)).Children(func() {
			gauge(func() float32 { return float32(now.Get().read) })
			say(func() string { return fmt.Sprintf(o.Read, now.Get().mins) }, 0.76, bold, kept, line, room).
				ContentTransition(ui.ContentTransition{})
			ui.Show(started, func() {
				dot()
				mute(func() string {
					return fmt.Sprintf(o.Left, int(math.Ceil(float64(now.Get().mins)*(1-now.Get().read))))
				}, 0.76, kept, line, room).ContentTransition(ui.ContentTransition{})
			})
		})
	})
}

// gauge is a clock in a ring filled to share.
func gauge(share func() float32) {
	at := ui.AnimateTo(share, ui.Smooth)
	box := ui.Box().BaseStyle(centered, s.Size(24)).Style(kept, accented)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		wide := r.W / 12
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-wide
		p.StrokePath(ring(cx, cy, rad), wide, s.Palette.Border)
		if at.Peek() > 0.001 {
			p.StrokePath(arc(cx, cy, rad, 0, 360*at.Peek()), wide, s.Palette.Accent)
		}
	})
	ui.Effect(func() {
		at.Get()
		box.Repaint()
	})
	box.Children(func() { glyph("clock", 12) })
}
