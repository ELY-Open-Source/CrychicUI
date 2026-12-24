package gallery

import (
	"github.com/ELY-Open-Source/CrychicUI/fx"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var fxEntries = []Entry{
	{406, "GridBackdrop", "fx", "Faint grid lines drifting behind content.", demoGridBackdrop},
	{407, "DotBackdrop", "fx", "A dot grid drifting behind content.", demoDotBackdrop},
	{408, "GradientBackdrop", "fx", "Accent to surface; the angle turns.", demoGradientBackdrop},
	{409, "Aurora", "fx", "Soft bands of theme colors moving.", demoAurora},
	{410, "Spotlight", "fx", "A soft light that follows the pointer.", demoSpotlight},
	{411, "Starfield", "fx", "Points flying out from the center.", demoStarfield},
	{412, "Particles", "fx", "Drifting dots that wrap at the edges.", demoParticles},
	{413, "Confetti", "fx", "A burst of falling, spinning pieces.", demoConfetti},
	{414, "Fireworks", "fx", "Shells rise and open into sparks.", demoFireworks},
	{415, "Snowfall", "fx", "Flakes falling with sway.", demoSnowfall},
	{416, "Rainfall", "fx", "Streaks falling at a slant.", demoRainfall},
	{417, "Bubbles", "fx", "Circles rising and fading.", demoBubbles},
	{418, "Meteors", "fx", "Streaks crossing diagonally.", demoMeteors},
	{419, "Sparkles", "fx", "Stars blinking around content.", demoSparkles},
	{420, "BorderBeam", "fx", "A light segment running round a border.", demoBorderBeam},
	{421, "ConicBorder", "fx", "A turning conic gradient border.", demoConicBorder},
	{422, "ShineBorder", "fx", "A sheen passing along the border.", demoShineBorder},
	{423, "MagicCard", "fx", "A card whose glow follows the pointer.", demoMagicCard},
	{424, "GradientText", "fx", "Text filled with a gradient.", demoGradientText},
	{425, "FlowingText", "fx", "Gradient text whose stops move.", demoFlowingText},
	{426, "ShinyText", "fx", "Text with a passing sheen.", demoShinyText},
	{427, "RetroGrid", "fx", "A perspective grid scrolling closer.", demoRetroGrid},
	{428, "RippleBackdrop", "fx", "Rings expanding behind content.", demoRippleBackdrop},
}

func init() { register(fxEntries...) }

// stage is the sample content the backdrops sit behind.
func stage() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).
		Children(func() { ui.Text("Every part moves").Style(bold, s.FontSize(20)) })
}

func demoGridBackdrop(log func(string)) { fx.GridBackdrop(stage).Style(s.Width(360)) }

func demoDotBackdrop(log func(string)) { fx.DotBackdrop(stage).Style(s.Width(360)) }

func demoGradientBackdrop(log func(string)) { fx.GradientBackdrop(stage).Style(s.Width(360)) }

func demoAurora(log func(string)) { fx.Aurora(stage).Style(s.Width(360)) }

func demoSpotlight(log func(string)) {
	hover(log, "light on", "light off", func() { fx.Spotlight(stage) }).Style(s.Width(360))
}

func demoStarfield(log func(string)) { fx.Starfield(stage).Style(s.Width(360)) }

func demoParticles(log func(string)) { fx.Particles(stage).Style(s.Width(360)) }

func demoConfetti(log func(string)) {
	trigger(log, "Celebrate", func(run *ui.Signal[uint64]) { fx.Confetti(run.Get, stage).Style(s.Width(360)) })
}

func demoFireworks(log func(string)) {
	trigger(log, "Launch", func(run *ui.Signal[uint64]) { fx.Fireworks(run.Get, stage).Style(s.Width(360)) })
}

func demoSnowfall(log func(string)) { fx.Snowfall(stage).Style(s.Width(360)) }

func demoRainfall(log func(string)) { fx.Rainfall(stage).Style(s.Width(360)) }

func demoBubbles(log func(string)) { fx.Bubbles(stage).Style(s.Width(360)) }

func demoMeteors(log func(string)) { fx.Meteors(stage).Style(s.Width(360)) }

func demoSparkles(log func(string)) {
	fx.Sparkles(func() { ui.Text("New").Style(bold, s.FontSize(24)) })
}

func demoBorderBeam(log func(string)) {
	fx.BorderBeam(func() { ui.Text("A beam runs round this card.") })
}

func demoConicBorder(log func(string)) {
	fx.ConicBorder(func() { ui.Text("Colors turn round this card.") })
}

func demoShineBorder(log func(string)) {
	fx.ShineBorder(func() { ui.Text("A sheen crosses this border.") })
}

func demoMagicCard(log func(string)) {
	hover(log, "glow on", "glow off", func() {
		fx.MagicCard(func() {
			ui.Text("Magic card").Style(bold)
			ui.Text("Move the pointer across it.")
		})
	}).Style(s.Width(300))
}

func demoGradientText(log func(string)) { fx.GradientText("Small parts, put together") }

func demoFlowingText(log func(string)) { fx.FlowingText("Colors that keep moving") }

func demoShinyText(log func(string)) { fx.ShinyText("Loading your feed") }

func demoRetroGrid(log func(string)) { fx.RetroGrid(stage).Style(s.Width(360)) }

func demoRippleBackdrop(log func(string)) { fx.RippleBackdrop(stage).Style(s.Width(360)) }
