package account

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SecurityStep is one account security recommendation.
type SecurityStep struct {
	ID, Title string
	Done      bool
}

// SecurityScoreOptions word the card; Done takes done and total.
type SecurityScoreOptions struct{ Label, Out, Strong, Fair, Weak, Done string }

// SecurityScore shows a score ring with steps.
func SecurityScore[V ui.ListValue[SecurityStep]](score func() int, steps V, o SecurityScoreOptions) ui.Element {
	bad := fmt.Sprintf("account: SecurityScore %q needs a 0-100 score and steps", o.Label)
	read := kit.List[SecurityStep](steps)
	if score == nil || read == nil {
		panic(bad)
	}
	def(&o.Label, "Security score")
	def(&o.Out, "/ 100")
	def(&o.Strong, "Strong")
	def(&o.Fair, "Fair")
	def(&o.Weak, "At risk")
	def(&o.Done, "%d of %d done")
	all := listed("SecurityScore", read, func(it SecurityStep) string { return it.ID }, func(list []SecurityStep) {
		if len(list) == 0 {
			panic(bad)
		}
		for _, it := range list {
			if it.Title == "" {
				panic(fmt.Sprintf("account: SecurityScore %q step needs a title", o.Label))
			}
		}
	})
	points := ui.NewMemo(func() int {
		v := score()
		if v < 0 || v > 100 {
			panic(bad)
		}
		return v
	})
	return card().Role(ui.RoleGroup).Children(func() {
		ui.Row().BaseStyle(row, s.Gap(16), s.Padding(16)).Style(filled).Children(func() {
			scoreDial(points, o)
			ui.Column().BaseStyle(s.Gap(4)).Style(rest).Children(func() {
				ui.Text(o.Label).Style(size(0.95), bold, filled)
				ui.DynamicOn(func() int { return band(points.Get()) }, func(at int) {
					chip := kit.Chip([]string{o.Weak, o.Fair, o.Strong}[at], bandInks[at]).Style(s.AlignSelf(s.Start))
					kit.Arrive(chip, kit.From{Scale: 0.7, Fade: 1}, 0)
				})
				kit.Muted(func() string {
					return fmt.Sprintf(o.Done, all.count(func(it SecurityStep) bool { return it.Done }), len(all.all.Get()))
				}).Style(size(0.78))
			})
		})
		ui.Column().BaseStyle(s.Gap(2), s.Padding(0, 8, 8, 8)).
			Style(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			stagger := kit.Stagger()
			all.each(func(_ string, item func() SecurityStep) {
				done := func() bool { return item().Done }
				stagger(ui.Row().BaseStyle(rowBase).Style(filled, rounded(1))).Children(func() {
					ui.DynamicOn(done, func(done bool) {
						mark, tint := "circle", s.Palette.TextMuted
						if done {
							mark, tint = "circle-check", s.Palette.Success
						}
						kit.Arrive(glyph(mark, 18).Style(s.TextColor(tint)), kit.From{Scale: 0.5, Fade: 1}, 0)
					})
					ui.Text(func() string { return item().Title }).Style(size(0.85), rest, s.When(done, muted))
				})
			})
		})
	})
}

var bandInks = []s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.Success}

// band is 0 at risk, 1 fair, 2 strong.
func band(score int) int {
	switch {
	case score >= 80:
		return 2
	case score >= 50:
		return 1
	}
	return 0
}

// scoreDial is a ring that fills to the score.
func scoreDial(points *ui.Memo[int], o SecurityScoreOptions) {
	rise := ui.Keyframes([]ui.Keyframe{{}, {At: 800 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	at := ui.AnimateTo(func() float32 { return float32(points.Get()) / 100 }, ui.Smooth)
	col := ui.AnimateColorTo(func() s.Color { return bandInks[band(points.Get())] }, ui.Snappy)
	dial := ui.Box().BaseStyle(middle, s.Size(88, 88)).Style(kept).Role(ui.RoleMeter).Label(o.Label).
		Range(0, 100, func() float64 { return float64(points.Get()) })
	dial.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		cx, cy, rad, fill := r.X+r.W/2, r.Y+r.H/2, r.W/2-t.Space(1), rise.Peek()*at.Peek()
		p.StrokePath(arc(cx, cy, rad, 1), t.Space(1.75), s.Palette.SurfaceHover)
		if fill > 0 {
			p.StrokePath(arc(cx, cy, rad, fill), t.Space(1.75), col.Peek())
		}
	}))
	repaint(dial, func() { rise.Get(); at.Get(); col.Get() })
	dial.Children(func() {
		ui.Column().BaseStyle(s.Align(s.Center)).Children(func() {
			kit.Numeric(func() string { return fmt.Sprint(points.Get()) }).Style(size(1.5), bold, kept)
			kit.Muted(o.Out).Style(size(0.7), kept)
		})
	})
}

// arc runs clockwise from the top for share.
func arc(cx, cy, r, share float32) *ui.Path {
	var p ui.Path
	n := 64
	for i := 0; i <= n; i++ {
		a := float64(share)*2*math.Pi*float64(i)/float64(n) - math.Pi/2
		x, y := cx+r*float32(math.Cos(a)), cy+r*float32(math.Sin(a))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return &p
}
