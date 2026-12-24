package health

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stage is a sleep stage.
type Stage int

const (
	Awake Stage = iota
	REM
	Light
	Deep
)

// SleepSpan is a stretch of the night in one stage.
type SleepSpan struct {
	Stage   Stage
	Minutes int
}

// SleepOptions word the chart; Start, if set, labels the axis.
type SleepOptions struct {
	Title, Asleep, Span, Short, Clock string
	Names                             [4]string
	// Start follows; nil or a zero time shows no axis.
	Start func() time.Time
}

// night is its spans and minutes, whole and by stage.
type night struct {
	spans []SleepSpan
	each  [4]int
	total int
}

// Sleep draws the night's stages as stepped bars.
func Sleep[V ui.ListValue[SleepSpan]](spans V, o SleepOptions) ui.Element {
	def(&o.Title, "Sleep")
	read := kit.List[SleepSpan](spans)
	now := ui.NewMemoFunc(func() (n night) {
		if read != nil {
			n.spans = read()
		}
		if len(n.spans) == 0 {
			panic(fmt.Sprintf("health: Sleep %q needs spans", o.Title))
		}
		for i, v := range n.spans {
			if v.Stage < Awake || v.Stage > Deep || v.Minutes < 1 || v.Minutes > 24*60-n.total {
				panic(fmt.Sprintf("health: Sleep %q span %d needs a stage and 1 or more minutes within a day", o.Title, i))
			}
			n.each[v.Stage] += v.Minutes
			n.total += v.Minutes
		}
		return n
	}, nil)
	def(&o.Asleep, "%s asleep")
	def(&o.Span, "%dh %02dm")
	def(&o.Short, "%dm")
	def(&o.Clock, "15:04")
	for i, n := range [...]string{"Awake", "REM", "Light", "Deep"} {
		def(&o.Names[i], n)
	}
	inks := [4]func() s.Color{always(s.Palette.Warning), blend(s.Palette.Accent, s.Palette.Danger, 0.35),
		always(s.Palette.Accent.Alpha(0.55)), blend(s.Palette.Accent, s.Palette.Text, 0.35)}
	span := func(m int) string {
		if m < 60 {
			return fmt.Sprintf(o.Short, m)
		}
		return fmt.Sprintf(o.Span, m/60, m%60)
	}
	asleep := func() string { return fmt.Sprintf(o.Asleep, span(now.Get().total-now.Get().each[Awake])) }
	start := func() (at time.Time) {
		if o.Start != nil {
			at = o.Start()
		}
		return at
	}
	return card(stackBase).Role(ui.RoleGroup).Children(func() {
		ui.Box().BaseStyle(headBase).Style(filled).Children(func() {
			kit.Arrive(tile("moon", always(s.Palette.Accent), 11), kit.From{Scale: 0.6, Fade: 1}, 0)
			ui.Column().BaseStyle(wordsBase).Style(flexible).Children(func() {
				kit.Muted(o.Title).Style(rem(0.72), fullLine)
				kit.Numeric(asleep).Style(rem(1.2), bold, fullLine)
			})
		})
		sleepChart(now).Label(o.Title).Value(asleep)
		ui.Show(func() bool { return !start().IsZero() }, func() {
			ui.Box().BaseStyle(across, s.Justify(s.SpaceBetween)).Style(filled).Children(func() {
				kit.Muted(func() string { return start().Format(o.Clock) }).Style(rem(0.66), kept)
				kit.Muted(func() string {
					return start().Add(time.Duration(now.Get().total) * time.Minute).Format(o.Clock)
				}).Style(rem(0.66), kept)
			})
		})
		ui.Box().BaseStyle(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(8)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			for i, name := range o.Names {
				arrive(ui.Box().BaseStyle(across, s.Gap(8)).Style(s.MinWidth(0))).Children(func() {
					ui.Box().BaseStyle(dotBase).Style(kept, s.Radius(kit.Space(0.75)), s.Background(inks[i]))
					kit.Muted(name).Style(rem(0.72), restLine)
					ui.Text(func() string { return span(now.Get().each[i]) }).Style(rem(0.76), bold, kept)
				})
			}
		})
	})
}

// sleepChart draws a lane per stage.
func sleepChart(now *ui.Memo[night]) ui.Element {
	const units = 28
	chart, grow := ui.Box().BaseStyle(s.Height(4*units)).Style(filled).Role(ui.RoleImage), drawIn(900*time.Millisecond, 0)
	ui.Effect(func() {
		now.Get()
		grow.Get()
		chart.Repaint()
	})
	return chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		t, n, lane, u := p.Theme(), now.Peek(), r.H/4, r.H/units
		inks := [4]s.Color{s.Palette.Warning, mixed(t, s.Palette.Accent, s.Palette.Danger, 0.35),
			s.Palette.Accent.Alpha(0.55), mixed(t, s.Palette.Accent, s.Palette.Text, 0.35)}
		for i := range 4 {
			p.Line(r.X, r.Y+lane*float32(i+1), r.X+r.W, r.Y+lane*float32(i+1), 1, s.Palette.Border.Alpha(0.6))
		}
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * grow.Peek(), H: r.H}, 0, func() {
			at := 0
			for _, v := range n.spans {
				x := r.X + r.W*float32(at)/float32(n.total)
				w := max(1, r.W*float32(v.Minutes)/float32(n.total))
				p.Fill(ui.Rect{X: x, Y: r.Y + lane*float32(v.Stage) + lane*0.15, W: w, H: lane * 0.7}, inks[v.Stage], u*0.75)
				at += v.Minutes
			}
		})
	}))
}
