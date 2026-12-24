package dashboard

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NPSWidgetOptions word the card; Score takes the NPS.
type NPSWidgetOptions struct{ Title, Score, Promoters, Passives, Detractors string }

// NPSWidget shows the score on a scale over three groups.
func NPSWidget[P, N, D ui.FloatValue](promoters P, passives N, detractors D, o NPSWidgetOptions) ui.Element {
	def(&o.Title, "Net Promoter Score")
	def(&o.Score, "NPS %d")
	def(&o.Promoters, "Promoters")
	def(&o.Passives, "Passives")
	def(&o.Detractors, "Detractors")
	reads := [3]func() int{whole(promoters), whole(passives), whole(detractors)}
	votes := ui.NewMemo(func() [3]int {
		v := [3]int{reads[0](), reads[1](), reads[2]()}
		if v[0] < 0 || v[1] < 0 || v[2] < 0 {
			panic("dashboard: NPSWidget needs counts of zero or more")
		}
		if v == [3]int{} {
			panic("dashboard: NPSWidget needs one response")
		}
		return v
	})
	total := func() float64 {
		v := votes.Get()
		return float64(v[0]) + float64(v[1]) + float64(v[2])
	}
	score := ui.NewMemo(func() int {
		v := votes.Get()
		return int(math.Round(100 * (float64(v[0]) - float64(v[2])) / total()))
	})
	number := numbers()
	return card().Children(func() {
		kit.CardHead("smile", o.Title, nil)
		stack(bodyBase).Children(func() {
			kit.Numeric(func() string { return fmt.Sprintf(o.Score, score.Get()) }).
				Style(rem(1.8), bold, kept, s.TextColor(func() s.Color { return scoreInk(score.Get()) }))
			scoreScale(o.Title, score)
			stack(s.Gap(8)).Children(func() {
				arrive := kit.Stagger()
				for i, group := range [...]struct {
					name string
					ink  s.Color
				}{{o.Promoters, s.Palette.Success}, {o.Passives, s.Palette.Warning}, {o.Detractors, s.Palette.Danger}} {
					part := func() float64 { return float64(votes.Get()[i]) / total() }
					arrive(stack(s.Gap(4))).Children(func() {
						line().Children(func() {
							ui.Box().BaseStyle(s.Size(10)).Style(kept, pill, s.Background(group.ink))
							ui.Text(group.name).Style(rem(0.85), restLine)
							kit.Numeric(func() string { return number(votes.Get()[i]) }).Style(rem(0.8), muted, kept)
							kit.Numeric(func() string { return percent(part()) }).BaseStyle(s.Width(40)).
								Style(rem(0.85), bold, kept, s.TextAlign(s.End))
						})
						progress(always(group.name), part, ui.NewAnimatedColor(group.ink, ui.Snappy))
					})
				}
			})
		})
	})
}

// scoreInk colors an NPS.
func scoreInk(score int) s.Color {
	switch {
	case score >= 50:
		return s.Palette.Success
	case score >= 0:
		return s.Palette.Warning
	}
	return s.Palette.Danger
}

// scoreScale marks the score from -100 to 100.
func scoreScale(name string, score *ui.Memo[int]) {
	scale := plot(always(name), 4)
	at := ui.AnimateTo(func() float32 { return float32(score.Get()+100) / 200 }, ui.Smooth)
	scale.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		u, w := r.H/4, r.W/3
		for i, ink := range [...]s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.Success} {
			p.Fill(ui.Rect{X: r.X + w*float32(i) + u/4, Y: r.Y + r.H/2 - u/2, W: w - u/2, H: u}, ink.Alpha(0.35), 999)
		}
		knob(p, r, at.Peek(), 3.5*u, 1.5*u, scoreInk(score.Peek()))
	}))
	repaint(scale, at.Get)
	repaint(scale, score.Get)
}
