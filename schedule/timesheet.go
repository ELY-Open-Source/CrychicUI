package schedule

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimesheetOptions word the sheet; Target is daily hours (default 8).
type TimesheetOptions struct {
	Title, Total string
	Days         [7]string
	Target       float64
}

var (
	sheetBase = s.Of(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(8), s.Padding(12))
	wellBase  = s.Size(24, 112)
)

// Timesheet shows hours per day and total.
func Timesheet[V ui.ListValue[float64]](hours V, o TimesheetOptions) ui.Element {
	read := kit.List[float64](hours)
	if read == nil {
		panic("schedule: Timesheet needs seven days")
	}
	def(&o.Title, "This week")
	def(&o.Total, "Total %.1f h")
	if o.Days == [7]string{} {
		o.Days = [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	}
	if o.Target == 0 {
		o.Target = 8
	}
	if o.Target < 0 || !finite(o.Target) {
		panic("schedule: Timesheet target must be positive")
	}
	type sheet struct {
		hours       [7]float64
		total, peak float64
	}
	now := ui.NewMemo(func() sheet {
		list := read()
		if len(list) != 7 {
			panic("schedule: Timesheet needs seven days")
		}
		v := sheet{peak: o.Target}
		for i, value := range list {
			if value < 0 || !finite(value) {
				panic("schedule: Timesheet hours must be nonnegative")
			}
			v.hours[i] = value
			v.total += value
			if !finite(v.total) {
				panic("schedule: Timesheet total overflow")
			}
			v.peak = max(v.peak, value)
		}
		return v
	})
	return card().Children(func() {
		kit.CardHead("timer", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Total, now.Get().total) }, s.Palette.Accent)
		})
		chart := ui.Box().BaseStyle(sheetBase).Style(filled).Role(ui.RoleGroup).Label(o.Title)
		ui.Effect(func() {
			now.Get()
			chart.Repaint()
		})
		chart.DrawOver(func(p *ui.Painter, r ui.Rect) {
			t := p.Theme()
			y := r.Y + t.Space(8) + t.Space(28)*float32(1-o.Target/now.Peek().peak)
			end := r.X + r.W - t.Space(3)
			for x := r.X + t.Space(3); x < end; x += t.Space(2) {
				p.Line(x, y, min(x+t.Space(1), end), y, 1, s.Palette.TextMuted.Alpha(0.6))
			}
		})
		chart.Children(func() {
			for i, day := range o.Days {
				value := func() float64 { return now.Get().hours[i] }
				ink := pick(func() bool { return value() > o.Target }, s.Palette.Warning, s.Palette.Accent)
				ui.Column().BaseStyle(s.Align(s.Center), s.Gap(4)).Style(share).Children(func() {
					kit.Numeric(func() string { return fmt.Sprintf("%.1f", value()) }).BaseStyle(s.Height(16)).
						Style(rem(0.7), bold, s.TextColor(blend(ink, 0.4)))
					well(func() float32 { return float32(value() / now.Get().peak) }, ink, time.Duration(i)*40*time.Millisecond)
					kit.Muted(day).Style(rem(0.65))
				})
			}
		})
	})
}

// well fills to part in ink, rising once after delay.
func well(part func() float32, ink func() s.Color, delay time.Duration) {
	box := ui.Box().BaseStyle(wellBase).Style(s.Radius(kit.Space(1)), s.Background(s.Palette.SurfaceHover.Alpha(0.6)))
	rise := ui.Keyframes([]ui.Keyframe{{}, {At: 500 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{Delay: delay})
	at, fill := ui.AnimateTo(part, ui.Smooth), ui.NewMemo(ink)
	ui.Effect(func() {
		rise.Get()
		at.Get()
		fill.Get()
		box.Repaint()
	})
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		h := r.H * at.Peek() * rise.Peek()
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, fill.Peek(), p.Theme().Space(1))
	})
}
