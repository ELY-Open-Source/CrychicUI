package schedule

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FocusBlock is one focus interval as day fractions.
type FocusBlock struct {
	Start, End float64
}

// FocusTimeOptions word the card; Total takes "3h 30m".
type FocusTimeOptions struct{ Title, Total string }

// FocusTime shows focus blocks in a day bar.
func FocusTime[V ui.ListValue[FocusBlock]](blocks V, o FocusTimeOptions) ui.Element {
	read := kit.List[FocusBlock](blocks)
	if read == nil {
		panic("schedule: FocusTime needs blocks")
	}
	def(&o.Title, "Focus time")
	def(&o.Total, "%s of focus")
	all := ui.NewMemoFunc(func() []FocusBlock {
		list, sum := read(), 0.0
		if len(list) == 0 {
			panic("schedule: FocusTime needs blocks")
		}
		for i, block := range list {
			if block.Start < 0 || block.End <= block.Start || block.End > 1 || !finite(block.Start) || !finite(block.End) {
				panic(fmt.Sprintf("schedule: FocusTime block %d is invalid", i))
			}
			sum += block.End - block.Start
		}
		if sum > 1 {
			panic("schedule: FocusTime blocks overlap past a day")
		}
		return list
	}, nil)
	total := func() string {
		sum := 0.0
		for _, block := range all.Get() {
			sum += block.End - block.Start
		}
		minutes := int(math.Round(sum * 24 * 60))
		return fmt.Sprintf(o.Total, fmt.Sprintf("%dh %02dm", minutes/60, minutes%60))
	}
	return card().Children(func() {
		kit.CardHead("target", o.Title, func() { kit.Chip(total, s.Palette.Accent) })
		ui.Column().BaseStyle(s.Gap(4), s.Padding(12)).Style(filled).Children(func() {
			bar := ui.Box().BaseStyle(s.Height(32)).Style(filled, s.Radius(kit.Radius(1)), s.Background(s.Palette.SurfaceHover.Alpha(0.6))).
				Role(ui.RoleImage).Label(o.Title)
			grow := ui.Keyframes([]ui.Keyframe{{}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			ui.Effect(func() {
				all.Get()
				grow.Get()
				bar.Repaint()
			})
			bar.Draw(func(p *ui.Painter, r ui.Rect) {
				kit.Inside(p.Theme().Radius, func(p *ui.Painter, r ui.Rect) {
					for h := 1; h < 24; h++ {
						x := r.X + r.W*float32(h)/24
						p.Line(x, r.Y+r.H*0.7, x, r.Y+r.H, 1, s.Palette.Border)
					}
					pad := r.H / 8
					for _, block := range all.Peek() {
						x := r.X + r.W*float32(block.Start)
						w := r.W * float32(block.End-block.Start) * grow.Peek()
						p.Fill(ui.Rect{X: x, Y: r.Y + pad, W: w, H: r.H - 2*pad}, s.Palette.Accent.Alpha(0.85), pad)
					}
				})(p, r)
			})
			ui.Row().Style(filled, s.Justify(s.SpaceBetween)).Children(func() {
				for _, h := range []int{0, 6, 12, 18, 24} {
					kit.Muted(fmt.Sprintf("%02d", h)).Style(rem(0.6), kept)
				}
			})
		})
	})
}
