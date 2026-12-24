package dashboard

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RevenueOptions word the card.
type RevenueOptions struct{ Title string }

var (
	switchBase = s.Of(s.Padding(12, 12, 0, 12))
	periodBase = s.Of(middle, s.Direction(s.Horizontal), s.Padding(3, 4))
	periodLook = s.Of(share, pill, muted, s.Hover(s.TextColor(s.Palette.Text)), s.Checked(s.TextColor(s.Palette.Text)))
)

// takings is a period's points, their sum and change.
type takings struct {
	points []Point
	total  float64
	change string
}

// Revenue charts a period with its total; cue Select.
func Revenue[P ui.ListValue[Point], N ui.ListValue[string]](points P, currency string, period *ui.Signal[string], periods N, o RevenueOptions) ui.Element {
	const bad = "dashboard: Revenue needs two points, a currency and periods"
	if currency == "" || period == nil {
		panic(bad)
	}
	def(&o.Title, "Revenue")
	readPoints, readPeriods := items[Point](points), items[string](periods)
	choices := ui.NewMemoFunc(func() []string {
		all := readPeriods()
		if len(all) == 0 {
			panic(bad)
		}
		unique("Revenue", all)
		return all
	}, slices.Equal[[]string])
	at := ui.NewMemo(func() int {
		i := slices.Index(choices.Get(), period.Get())
		if i < 0 {
			panic(fmt.Sprintf("dashboard: Revenue period %q is not among %q", period.Get(), choices.Get()))
		}
		return i
	})
	now := ui.NewMemoFunc(func() takings { return takingsOf(readPoints(), bad) }, nil)
	root := card()
	choose := func(name string) {
		if period.Peek() == name {
			return
		}
		period.Set(name)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("Revenue", "period", "index", slices.Index(choices.Peek(), name))
	}
	return root.Children(func() {
		kit.CardHead("chart-line", o.Title, nil)
		ui.Box().BaseStyle(switchBase).Style(filled).Children(func() { periodSwitch(choices, at, choose) })
		stack(tightBox).Children(func() {
			line().Children(func() {
				typography.Money(func() float64 { return now.Get().total }, currency).Style(rem(1.6), bold, flexible)
				deltaChip(func() string { return now.Get().change })
			})
			series(always("Revenue"), always(o.Title), func() []Point { return now.Get().points }, ui.NewAnimatedColor(s.Palette.Accent, ui.Snappy), 30)
			ends(func() string { return now.Get().points[0].Label }, func() string { return now.Get().points[len(now.Get().points)-1].Label })
		})
	})
}

// takingsOf checks and sums points; bad words too few.
func takingsOf(points []Point, bad string) takings {
	if len(points) < 2 {
		panic(bad)
	}
	v := takings{points: points}
	for _, p := range points {
		if p.Value < 0 || !finite(p.Value) {
			panic(fmt.Sprintf("dashboard: Revenue point %q needs a finite value of zero or more", p.Label))
		}
		v.total += p.Value
	}
	if !finite(v.total) {
		panic("dashboard: Revenue total overflows")
	}
	if first, last := points[0].Value, points[len(points)-1].Value; first > 0 {
		change := 100 * ((last - first) / first)
		if !finite(change) {
			panic("dashboard: Revenue change overflows")
		}
		v.change = fmt.Sprintf("%+.1f%%", change)
	}
	return v
}

// periodSwitch is a row of periods over a sliding thumb.
func periodSwitch(choices *ui.Memo[[]string], at *ui.Memo[int], choose func(name string)) {
	x := ui.AnimateTo(func() float32 { return float32(at.Get()) }, ui.Snappy)
	ui.Box().BaseStyle(s.Padding(2)).Style(filled, pill, s.Background(s.Palette.Surface)).Children(func() {
		seg := ui.Box().BaseStyle(across).Style(filled).Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
			w := r.W / float32(len(choices.Peek()))
			p.Fill(ui.Rect{X: r.X + x.Peek()*w, Y: r.Y, W: w, H: r.H}, s.Palette.Background, 999)
		}))
		repaint(seg, x.Get)
		repaint(seg, choices.Get)
		seg.Children(func() {
			ui.For(choices, func(name string) string { return name }, func(name string) {
				b := kit.Press(ui.ButtonBase().BaseStyle(periodBase).Style(periodLook)).Label(name)
				b.Checked(func() bool { return choices.Get()[at.Get()] == name }).OnClick(func() { choose(name) })
				b.Children(func() { ui.Text(name).Style(rem(0.75), bold, restLine, s.TextAlign(s.Center)) })
			})
		})
	})
}
