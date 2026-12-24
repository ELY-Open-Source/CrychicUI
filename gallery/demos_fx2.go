package gallery

import (
	"github.com/ELY-Open-Source/CrychicUI/fx"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var fxEntries2 = []Entry{
	{429, "Waves", "fx", "Layered sine lines moving.", demoWaves},
	{430, "Blob", "fx", "A soft shape morphing.", demoBlob},
	{431, "OrbitRings", "fx", "Dots orbiting on concentric rings.", demoOrbitRings},
	{432, "DotGlobe", "fx", "A sphere of dots turning.", demoDotGlobe},
	{433, "Beam", "fx", "Light running between two anchors.", demoBeam},
	{434, "ShimmerSurface", "fx", "A surface with a slow sheen.", demoShimmerSurface},
	{435, "Grain", "fx", "Faint dots dithering over content.", demoGrain},
	{436, "Vignette", "fx", "Edges darkening toward the corners.", demoVignette},
	{437, "Frosted", "fx", "A panel blurring what lies behind it.", demoFrosted},
	{438, "Scanlines", "fx", "Horizontal lines rolling down.", demoScanlines},
	{439, "Halftone", "fx", "Dots sized by a turning gradient.", demoHalftone},
	{440, "Pattern", "fx", "Stripes or checks drifting.", demoPattern},
	{441, "MatrixRain", "fx", "Columns of falling glyphs.", demoMatrixRain},
	{442, "Caret", "fx", "A blinking text caret.", demoCaret},
	{443, "Trail", "fx", "Dots fading behind the pointer.", demoTrail},
	{444, "ClickBurst", "fx", "Particles bursting at each click.", demoClickBurst},
	{445, "LightRays", "fx", "Rays fanning from a corner.", demoLightRays},
	{446, "ConicSpin", "fx", "A conic gradient turning.", demoConicSpin},
	{447, "Plasma", "fx", "Cells colored by moving sine fields.", demoPlasma},
	{448, "WaterRipple", "fx", "A ring expanding from each click.", demoWaterRipple},
	{449, "Flicker", "fx", "Text flickering like a failing sign.", demoFlicker},
	{450, "Mesh", "fx", "A four-corner color mesh shifting.", demoMesh},
}

func init() { register(fxEntries2...) }

func demoWaves(log func(string)) { fx.Waves(stage).Style(s.Width(360)) }

func demoBlob(log func(string)) { fx.Blob(stage).Style(s.Width(360)) }

func demoOrbitRings(log func(string)) { fx.OrbitRings(stage).Style(s.Width(360)) }

func demoDotGlobe(log func(string)) { fx.DotGlobe(stage).Style(s.Width(360)) }

func demoBeam(log func(string)) {
	fx.Beam(ui.Point{X: 0.1, Y: 0.8}, ui.Point{X: 0.9, Y: 0.8}, stage).Style(s.Width(360))
}

func demoShimmerSurface(log func(string)) { fx.ShimmerSurface(stage).Style(s.Width(360)) }

func demoGrain(log func(string)) { fx.Grain(stage).Style(s.Width(360)) }

func demoVignette(log func(string)) { fx.Vignette(stage).Style(s.Width(360)) }

func demoFrosted(log func(string)) {
	fx.Aurora(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).
			Children(func() {
				fx.Frosted(func() { ui.Text("Frosted glass").Style(bold) }).Style(s.AlignSelf(s.Center))
			})
	}).Style(s.Width(360))
}

func demoScanlines(log func(string)) { fx.Scanlines(stage).Style(s.Width(360)) }

func demoHalftone(log func(string)) { fx.Halftone(stage).Style(s.Width(360)) }

func demoPattern(log func(string)) {
	kind := ui.NewSignal(fx.Stripes)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Button("Switch pattern").Style(s.AlignSelf(s.Start)).OnClick(func() {
			next, name := fx.Checks, "checks"
			if kind.Peek() == fx.Checks {
				next, name = fx.Stripes, "stripes"
			}
			kind.Set(next)
			log(name)
		})
		fx.Pattern(fx.PatternOptions{Kind: kind.Get}, stage).Style(s.Width(360))
	})
}

func demoMatrixRain(log func(string)) { fx.MatrixRain(stage).Style(s.Width(360)) }

func demoCaret(log func(string)) {
	ui.Row().Style(s.Gap(2)).Children(func() {
		ui.Text("Search")
		fx.Caret()
	})
}

func demoTrail(log func(string)) {
	hover(log, "trail on", "trail off", func() { fx.Trail(stage) }).Style(s.Width(360))
}

func demoClickBurst(log func(string)) {
	fx.ClickBurst(fx.ClickBurstOptions{OnClick: func() { log("burst") }}, stage).Style(s.Width(360))
}

func demoLightRays(log func(string)) { fx.LightRays(stage).Style(s.Width(360)) }

func demoConicSpin(log func(string)) { fx.ConicSpin(stage).Style(s.Width(360)) }

func demoPlasma(log func(string)) { fx.Plasma(stage).Style(s.Width(360)) }

func demoWaterRipple(log func(string)) {
	fx.WaterRipple(fx.WaterRippleOptions{OnClick: func() { log("ripple") }}, stage).Style(s.Width(360))
}

func demoFlicker(log func(string)) { fx.Flicker("OPEN LATE") }

func demoMesh(log func(string)) { fx.Mesh(stage).Style(s.Width(360)) }
