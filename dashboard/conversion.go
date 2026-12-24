package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FunnelStage is one conversion stage.
type FunnelStage struct {
	ID, Label string
	Count     int
}

// ConversionOptions word the card; Overall takes the end rate.
type ConversionOptions struct{ Title, Overall string }

var stepBase = s.Of(middle, s.Direction(s.Horizontal), s.Gap(4))

// Conversion shows a funnel with each step's rate.
func Conversion[V ui.ListValue[FunnelStage]](stages V, o ConversionOptions) ui.Element {
	def(&o.Title, "Conversion")
	def(&o.Overall, "%s overall")
	list := listed(items[FunnelStage](stages), func(f FunnelStage) string { return f.ID }, fmt.Sprintf("dashboard: Conversion %q", o.Title), func(all []FunnelStage) {
		if len(all) < 2 || all[0].Count <= 0 {
			panic("dashboard: Conversion needs two stages and a positive first count")
		}
		for i, f := range all {
			if f.Count < 0 || i > 0 && f.Count > all[i-1].Count {
				panic(fmt.Sprintf("dashboard: Conversion stage %q needs a count no larger than the one before", f.Label))
			}
		}
		unique("Conversion", column(all, func(f FunnelStage) string { return f.Label }))
	})
	rate := func(a, b int) string {
		if b == 0 {
			return "0%"
		}
		return percent(float64(a) / float64(b))
	}
	number := numbers()
	return card().Children(func() {
		kit.CardHead("filter", o.Title, func() {
			kit.Chip(func() string {
				all := list.all.Get()
				return fmt.Sprintf(o.Overall, rate(all[len(all)-1].Count, all[0].Count))
			}, s.Palette.Accent)
		})
		stack(s.Gap(4), s.Padding(12)).Children(func() {
			arrive := kit.Stagger()
			list.each(func(_ string, stage func() FunnelStage, place func() int) {
				arrive(stack(s.Gap(4))).Children(func() {
					ui.Show(func() bool { return place() > 0 }, func() {
						ui.Box().BaseStyle(stepBase).Style(filled, muted).Children(func() {
							glyph("arrow-down", 12)
							kit.Numeric(func() string {
								all := list.all.Get()
								return rate(stage().Count, all[min(max(place()-1, 0), len(all)-1)].Count)
							}).Style(rem(0.7), bold, kept)
						})
					})
					line().Children(func() {
						ui.Text(func() string { return stage().Label }).Style(rem(0.85), bold, restLine)
						kit.Numeric(func() string { return number(stage().Count) }).Style(rem(0.85), kept)
					})
					funnelBar(list, stage, place)
				})
			})
		})
	})
}

// funnelBar is a centered bar, fainter down the funnel.
func funnelBar(list rows[FunnelStage], stage func() FunnelStage, place func() int) {
	bar := plot(func() string { return stage().Label }, 6)
	w := ui.AnimateTo(func() float32 { return float32(float64(stage().Count) / float64(list.all.Get()[0].Count)) }, ui.Smooth)
	ink := ui.NewMemo(func() s.Color { return s.Palette.Accent.Alpha(1 - 0.5*float32(place())/float32(list.last())) })
	bar.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		u := r.H / 6
		bw := max(u, r.W*w.Peek())
		p.Fill(ui.Rect{X: r.X + (r.W-bw)/2, Y: r.Y, W: bw, H: r.H}, ink.Peek(), u)
	}))
	repaint(bar, w.Get)
	repaint(bar, ink.Get)
}
