package health

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BMIOptions word the scale; Bands run under to obese.
type BMIOptions struct {
	Title string
	Bands [4]string
}

// BMI places body mass index on a 15–40 band scale.
func BMI[K, M ui.FloatValue](kg K, meters M, o BMIOptions) ui.Element {
	def(&o.Title, "BMI")
	for i, b := range [...]string{"Underweight", "Healthy", "Overweight", "Obese"} {
		def(&o.Bands[i], b)
	}
	weight, height := num(kg), num(meters)
	bmi := ui.NewMemo(func() float64 {
		kg, meters := weight(), height()
		if !(kg >= 2 && kg <= 500) || !(meters >= 0.4 && meters <= 2.6) {
			panic(fmt.Sprintf("health: BMI %q needs 2 to 500 kg and 0.4 to 2.6 m, got %v and %v", o.Title, kg, meters))
		}
		return kg / (meters * meters)
	})
	cuts := [5]float64{15, 18.5, 25, 30, 40}
	band := func() int {
		for i := 1; i < 4; i++ {
			if bmi.Get() < cuts[i] {
				return i - 1
			}
		}
		return 3
	}
	inks := [4]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	shown := func() string { return fmt.Sprintf("%.1f", math.Floor(bmi.Get()*10)/10) }
	onScale := func() float64 { return max(15, min(40, bmi.Get())) }
	root := card(stackBase).Role(ui.RoleMeter).Label(o.Title).Range(15, 40, onScale).
		Value(func() string { return shown() + " " + o.Bands[band()] })
	return root.Children(func() {
		ui.Box().BaseStyle(headBase).Style(filled).Children(func() {
			ui.Column().BaseStyle(wordsBase).Style(flexible).Children(func() {
				kit.Muted(o.Title).Style(rem(0.72), fullLine)
				kit.Numeric(shown).Style(rem(1.6), bold, kept)
			})
			ui.DynamicOn(band, func(b int) { kit.Arrive(kit.Chip(o.Bands[b], inks[b]), popping, 0) })
		})
		scale := ui.Box().BaseStyle(s.Height(28)).Style(filled)
		at := ui.AnimateTo(func() float32 { return float32((onScale() - 15) / 25) }, ui.Bouncy)
		ui.Effect(func() {
			at.Get()
			scale.Repaint()
		})
		scale.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			bar, u := r.H*0.4, r.H/7
			y := r.Y + r.H - bar
			for i, ink := range inks {
				a := float32((cuts[i] - 15) / 25)
				b := float32((cuts[i+1] - 15) / 25)
				p.Fill(ui.Rect{X: r.X + r.W*a + 1, Y: y, W: r.W*(b-a) - 2, H: bar}, ink.Alpha(0.75), bar/2)
			}
			mx := r.X + r.W*max(0, min(1, at.Peek()))
			var tip ui.Path
			tip.MoveTo(mx-u*1.5, r.Y).LineTo(mx+u*1.5, r.Y).LineTo(mx, y-u/2)
			p.FillPath(tip.Close(), s.Palette.Text)
		}))
		ui.Row().Style(filled).Children(func() {
			for i, name := range o.Bands {
				kit.Muted(name).Style(rem(0.6), s.Grow(float32((cuts[i+1]-cuts[i])/25)), s.Basis(0), s.MinWidth(0),
					s.TextAlign(s.Center), s.SingleLine(true))
			}
		})
	})
}
