package datetime

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CalendarHeatOptions tune a CalendarHeat.
type CalendarHeatOptions struct {
	// Caption formats a hovered day's count and date.
	Caption string
}

// CalendarHeat shades day cells by count, one column per week.
func CalendarHeat[V ui.ListValue[int]](label string, from func() time.Time, counts V, o CalendarHeatOptions) ui.Element {
	const bad = "datetime: CalendarHeat needs a label, a first day and counts"
	read := kit.List[int](counts)
	if label == "" || from == nil || read == nil {
		panic(bad)
	}
	def(&o.Caption, "%d on %s")
	type heat struct {
		from            time.Time
		counts          []int
		lead, cols, top int
	}
	c, where := ui.Current(), regional()
	data := ui.NewMemoFunc(func() heat {
		h := heat{from: from(), counts: read()}
		if h.from.IsZero() || len(h.counts) == 0 {
			panic(bad)
		}
		for i, n := range h.counts {
			if n < 0 {
				panic(fmt.Sprintf("datetime: CalendarHeat count %d is %d", i, n))
			}
			h.top = max(h.top, n)
		}
		h.lead = where().weekday(h.from)
		h.cols = (h.lead + len(h.counts) + 6) / 7
		return h
	}, nil)
	hover := ui.NewSignal(-1)
	// Seven cells and six gaps of a fifth each.
	pitch := func(height float32) (cell, step float32) { return height / 8.2, height / 8.2 * 1.2 }
	root := ui.Column().BaseStyle(s.Gap(6)).Style(start)
	return root.Children(func() {
		plot := ui.Box().BaseStyle(s.Height(82)).Style(s.Width(func() float32 {
			t := c.Theme()
			return float32(data.Get().cols)*t.Space(3) - t.Space(0.5)
		})).Role(ui.RoleImage).Label(label)
		sweep := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		plot.OnPointerMove(func(x, y float32) {
			h := data.Peek()
			_, step := pitch(plot.LayoutBounds().H)
			i := int(x/step)*7 + int(y/step) - h.lead
			if i < 0 || i >= len(h.counts) {
				i = -1
			}
			hover.Set(i)
		}).OnHover(func(in bool) {
			if !in {
				hover.Set(-1)
			}
		})
		plot.Draw(func(p *ui.Painter, r ui.Rect) {
			h, k := data.Peek(), sweep.Peek()
			cell, step := pitch(r.H)
			for i, n := range h.counts {
				col, row := (h.lead+i)/7, (h.lead+i)%7
				a := min(1, max(0, k*float32(h.cols)-float32(col)))
				if a == 0 {
					continue
				}
				fill := s.Palette.Border
				if n > 0 {
					fill = s.Palette.Accent.Alpha(0.25 + 0.75*float32(n)/float32(h.top))
				}
				if i == hover.Peek() {
					fill = s.Palette.Text
				}
				p.Fill(ui.Rect{X: r.X + float32(col)*step, Y: r.Y + float32(row)*step, W: cell, H: cell}, fill.Alpha(a), cell/5)
			}
		})
		ui.Effect(func() {
			data.Get()
			sweep.Get()
			hover.Get()
			plot.Repaint()
		})
		kit.Muted(func() string {
			h, i := data.Get(), hover.Get()
			if i < 0 || i >= len(h.counts) {
				return ""
			}
			return fmt.Sprintf(o.Caption, h.counts[i], where().write(h.from.AddDate(0, 0, i), "yMMMd"))
		}).BaseStyle(s.MinHeight(20)).Style(s.FontSize(kit.Rem(0.85)))
	})
}
