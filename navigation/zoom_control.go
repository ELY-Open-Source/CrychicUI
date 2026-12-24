package navigation

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/motion"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ZoomControlOptions tune a ZoomControl; zero values take defaults.
type ZoomControlOptions struct {
	Min, Max, Step, FitTo float64
	Out, In, Fit          string
}

var (
	zoomBase = s.Of(across, s.Gap(4), s.Padding(2))
	zoomText = s.Of(center, s.Width(56))
)

// ZoomControl is minus, a rolling percent, plus and fit.
func ZoomControl(label string, zoom *ui.Signal[float64], o ZoomControlOptions) ui.Element {
	if o.Min == 0 {
		o.Min = 0.25
	}
	if o.Max == 0 {
		o.Max = 4
	}
	if o.Step == 0 {
		o.Step = 0.25
	}
	if o.FitTo == 0 {
		o.FitTo = 1
	}
	for _, v := range []float64{o.Min, o.Max, o.Step, o.FitTo} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			panic(fmt.Sprintf("navigation: ZoomControl %q options must be finite", label))
		}
	}
	bad := fmt.Sprintf("navigation: ZoomControl %q needs a zoom inside a valid range", label)
	if label == "" || zoom == nil || o.Min <= 0 || o.Min >= o.Max || o.Step <= 0 || o.FitTo < o.Min || o.FitTo > o.Max {
		panic(bad)
	}
	needs(func() bool { return zoom.Get() >= o.Min && zoom.Get() <= o.Max }, bad)
	def(&o.Out, "Zoom out")
	def(&o.In, "Zoom in")
	def(&o.Fit, "Fit")
	root := ui.Row().BaseStyle(zoomBase).Style(start, framed, s.Background(s.Palette.Surface), s.Radius(kit.Radius(1))).
		FocusGroup(ui.Horizontal).Label(label)
	set := func(v float64) {
		if v == zoom.Peek() {
			return
		}
		zoom.Set(v)
		root.SetChanged()
		kit.Log("ZoomControl", "zoomed", "percent", math.Round(v*100))
	}
	stepped := func(by float64) float64 { return math.Round((zoom.Peek()+by)/o.Step) * o.Step }
	return root.Children(func() {
		arrowButton(o.Out, always("minus"), func() bool { return zoom.Get() <= o.Min }, sound.Tick, func() { set(max(o.Min, stepped(-o.Step))) })
		ui.Row().BaseStyle(zoomText).Children(func() {
			motion.RollingDigits(func() int64 { return int64(math.Round(zoom.Get() * 100)) }).Style(s.FontSize(kit.Rem(0.9)))
			ui.Text("%")
		})
		arrowButton(o.In, always("plus"), func() bool { return zoom.Get() >= o.Max }, sound.Tick, func() { set(min(o.Max, stepped(o.Step))) })
		arrowButton(o.Fit, always("scan"), func() bool { return zoom.Get() == o.FitTo }, sound.Tick, func() { set(o.FitTo) })
	})
}
