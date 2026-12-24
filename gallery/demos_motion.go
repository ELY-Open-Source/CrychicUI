package gallery

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var motionEntries = []Entry{
	{351, "FadeIn", "motion", "Content fades in when built or replayed.", demoFadeIn},
	{352, "SlideIn", "motion", "Content slides in from an edge.", demoSlideIn},
	{353, "ScaleIn", "motion", "Content scales up from 0.9.", demoScaleIn},
	{354, "BlurIn", "motion", "Content sharpens from a blur.", demoBlurIn},
	{355, "FlipIn", "motion", "Content turns in about its top edge.", demoFlipIn},
	{356, "Stagger", "motion", "Items arrive one step after another.", demoStagger},
	{357, "Typewriter", "motion", "Types letter by letter; ticks per word.", demoTypewriter},
	{358, "Scramble", "motion", "Letters scramble, then settle.", demoScramble},
	{359, "WordRotate", "motion", "Words take turns, sliding up.", demoWordRotate},
	{360, "WordFade", "motion", "Words fade in one after another.", demoWordFade},
	{361, "LetterPull", "motion", "Letters drop in from above.", demoLetterPull},
	{362, "WaveText", "motion", "Letters bob in a wave.", demoWaveText},
	{363, "NumberTicker", "motion", "Counts to a value with easing.", demoNumberTicker},
	{364, "RollingDigits", "motion", "Digits roll on change.", demoRollingDigits},
	{365, "Marquee", "motion", "A row scrolling in a loop; hover pauses.", demoMarquee},
	{366, "VerticalMarquee", "motion", "A column scrolling in a loop.", demoVerticalMarquee},
	{367, "FlipCard", "motion", "Click to turn front to back.", demoFlipCard},
	{368, "TiltCard", "motion", "Turns toward the pointer; springs flat.", demoTiltCard},
	{369, "HoverZoom", "motion", "Content zooms inside its clip on hover.", demoHoverZoom},
	{370, "Parallax", "motion", "Layers move against the pointer by depth.", demoParallax},
	{371, "Bob", "motion", "Content floats up and down.", demoBob},
	{372, "Shake", "motion", "Shakes when asked.", demoShake},
	{373, "Wiggle", "motion", "Rocks a few degrees when asked.", demoWiggle},
	{374, "Jump", "motion", "Bounces once when asked.", demoJump},
	{375, "Breathe", "motion", "Opacity pulses in a loop.", demoBreathe},
	{376, "Beat", "motion", "Scales like a heartbeat.", demoBeat},
	{377, "Spinning", "motion", "Turns continuously.", demoSpinning},
	{378, "Orbit", "motion", "Items circle a center.", demoOrbit},
}

func init() { register(motionEntries...) }

// numbers lists 1 through n.
func numbers(n int) []int {
	all := make([]int, n)
	for i := range all {
		all[i] = i + 1
	}
	return all
}

// itself keys an item by its own value.
func itself[K comparable](k K) K { return k }

// replay builds a Replay button that makes the arrival anew.
func replay(log func(string), arrive func()) {
	n := ui.NewSignal(0)
	ui.Column().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Button("Replay").OnClick(func() {
			n.Set(n.Peek() + 1)
			log(fmt.Sprintf("replay %d", n.Peek()))
		})
		ui.DynamicOn(n.Get, func(int) { arrive() })
	})
}

func demoFadeIn(log func(string)) {
	run := ui.NewSignal(uint64(0))
	ui.Column().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Button("Fade again").OnClick(func() {
			run.Set(run.Peek() + 1)
			log(fmt.Sprintf("run %d", run.Peek()))
		})
		motion.FadeIn(run.Get, func() { tile("Hello again", 44) })
	})
}

func demoSlideIn(log func(string)) {
	side, names := ui.NewSignal(0), []string{"bottom", "top", "start", "end"}
	ui.Column().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Button("Next edge").OnClick(func() {
			side.Set((side.Peek() + 1) % 4)
			log("from " + names[side.Peek()])
		})
		ui.DynamicOn(side.Get, func(i int) {
			motion.SlideIn(motion.SlideInOptions{From: motion.Side(i)}, func() { tile("From the "+names[i], 44) })
		})
	})
}

func demoScaleIn(log func(string)) {
	replay(log, func() { motion.ScaleIn(func() { tile("Scaled in", 44) }) })
}

func demoBlurIn(log func(string)) {
	replay(log, func() { motion.BlurIn(func() { tile("In focus", 44) }) })
}

func demoFlipIn(log func(string)) {
	replay(log, func() { motion.FlipIn(func() { tile("Turned in", 44) }) })
}

func demoStagger(log func(string)) {
	n := ui.NewSignal(4)
	ui.Column().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Button("Add row").OnClick(func() {
			n.Set(n.Peek() + 1)
			log(fmt.Sprintf("rows %d", n.Peek()))
		})
		motion.Stagger(func() []int { return numbers(n.Get()) }, itself[int],
			func(row int) { tile(fmt.Sprintf("Row %d", row), 44) }, motion.StaggerOptions{})
	})
}

func demoTypewriter(log func(string)) {
	i, lines := ui.NewSignal(0), []string{"Small parts, put together well.", "Every part moves.", "Sound on every action."}
	ui.Column().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Button("Next line").OnClick(func() {
			i.Set((i.Peek() + 1) % len(lines))
			log(fmt.Sprintf("line %d", i.Peek()+1))
		})
		motion.Typewriter(func() string { return lines[i.Get()] }, motion.TypewriterOptions{})
	})
}

func demoScramble(log func(string)) {
	i, words := ui.NewSignal(0), []string{"CRYCHIC", "MOTION", "SIGNAL"}
	ui.Column().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Button("Next word").OnClick(func() {
			i.Set((i.Peek() + 1) % len(words))
			log("word " + words[i.Peek()])
		})
		motion.Scramble(func() string { return words[i.Get()] }, motion.ScrambleOptions{}).Style(s.FontSize(24), bold)
	})
}

func demoWordRotate(log func(string)) {
	ui.Row().Style(s.Gap(6)).Children(func() {
		ui.Text("Build")
		motion.WordRotate([]string{"fast", "calm", "clear"}, motion.WordRotateOptions{}).OnChange(func() { log("rotated") })
	})
}

func demoWordFade(log func(string)) {
	replay(log, func() { motion.WordFade("Each word arrives on its own beat.").Style(s.Width(320)) })
}

func demoLetterPull(log func(string)) {
	replay(log, func() { motion.LetterPull("Crychic") })
}

func demoWaveText(log func(string)) { motion.WaveText("Hello, wave") }

func demoNumberTicker(log func(string)) {
	v := ui.NewSignal(1280.0)
	ui.Column().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Add 250").OnClick(func() {
				v.Set(v.Peek() + 250)
				log(fmt.Sprintf("value %.0f", v.Peek()))
			})
			ui.Button("Reset").OnClick(func() {
				v.Set(0)
				log("value 0")
			})
		})
		motion.NumberTicker(v, motion.NumberTickerOptions{}).Style(s.FontSize(32), bold)
	})
}

func demoRollingDigits(log func(string)) {
	v := ui.NewSignal(int64(128))
	step := func(by int64) func() {
		return func() {
			v.Set(v.Peek() + by)
			log(fmt.Sprintf("value %d", v.Peek()))
		}
	}
	ui.Row().Style(s.Gap(12)).Children(func() {
		ui.Button("−1").OnClick(step(-1))
		motion.RollingDigits(v.Get)
		ui.Button("+1").OnClick(step(1))
	})
}

func demoMarquee(log func(string)) {
	hover(log, "paused", "resumed", func() {
		motion.Marquee(motion.MarqueeOptions{}, func() {
			ui.Row().Style(s.Gap(24)).Children(func() {
				for _, text := range []string{"Free shipping", "New colors", "Members save ten percent"} {
					ui.Text(text)
				}
			})
		})
	}).Style(s.Width(360))
}

func demoVerticalMarquee(log func(string)) {
	hover(log, "paused", "resumed", func() {
		motion.VerticalMarquee(motion.VerticalMarqueeOptions{Height: 120}, func() {
			ui.Column().Style(s.Gap(10)).Children(func() {
				for _, text := range []string{"Ada joined", "Build 42 passed", "Lin left a review", "Deploy finished"} {
					ui.Text(text)
				}
			})
		})
	}).Style(s.Width(240))
}

func demoFlipCard(log func(string)) {
	flipped := ui.NewSignal(false)
	ui.Column().Style(s.Width(240)).Children(func() {
		motion.FlipCard("Flip card", flipped, func() { ui.Text("Question: what moves?") }, func() { ui.Text("Answer: every part.") }).
			OnChange(func() { log(fmt.Sprintf("flipped: %v", flipped.Peek())) })
	})
}

func demoTiltCard(log func(string)) {
	hover(log, "tilting", "springs flat", func() {
		motion.TiltCard(func() {
			ui.Text("Tilt me").Style(bold)
			ui.Text("The card turns toward the pointer.")
		})
	}).Style(s.Width(260))
}

func demoHoverZoom(log func(string)) {
	hover(log, "zoom in", "zoom out", func() {
		motion.HoverZoom(func() {
			ui.Box().Style(s.Size(260, 140), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Accent.Alpha(0.4))).Children(func() {
				ui.Icon(icon.Must("mountain")).Style(s.Size(48, 48), s.TextColor(s.Palette.Accent))
			})
		})
	})
}

func demoParallax(log func(string)) {
	layers := []motion.ParallaxLayer{{ID: "far", Depth: 0.2}, {ID: "middle", Depth: 0.6}, {ID: "near", Depth: 1.4}}
	discs := map[string]struct {
		size s.Length
		tint float32
	}{"far": {220, 0.15}, "middle": {120, 0.45}, "near": {48, 1}}
	hover(log, "pointer in", "pointer out", func() {
		motion.Parallax(layers, func(id string) {
			disc := discs[id]
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				// The solid disc hides the layers behind the tint.
				ui.Box().Style(s.Size(disc.size), s.Radius(999), s.Background(s.Palette.Background)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(999), s.Background(s.Palette.Accent.Alpha(disc.tint)))
				})
			})
		}, motion.ParallaxOptions{Height: 180})
	}).Style(s.Width(320))
}

func demoBob(log func(string)) {
	motion.Bob(func() { ui.Icon(icon.Must("rocket")).Style(s.Size(32, 32), s.AlignSelf(s.Start)) })
}

func demoShake(log func(string)) {
	trigger(log, "Wrong code", func(run *ui.Signal[uint64]) { motion.Shake(run.Get, func() { tile("PIN", 44) }) })
}

func demoWiggle(log func(string)) {
	trigger(log, "Ring", func(run *ui.Signal[uint64]) {
		motion.Wiggle(run.Get, func() { ui.Icon(icon.Must("bell")).Style(s.Size(24, 24)) })
	})
}

func demoJump(log func(string)) {
	trigger(log, "New message", func(run *ui.Signal[uint64]) {
		motion.Jump(run.Get, func() { ui.Icon(icon.Must("mail")).Style(s.Size(24, 24)) })
	})
}

func demoBreathe(log func(string)) {
	motion.Breathe(func() { tile("Listening…", 44) })
}

func demoBeat(log func(string)) {
	motion.Beat(func() {
		ui.Icon(icon.Must("heart")).Style(s.Size(32, 32), s.AlignSelf(s.Start), s.TextColor(s.Palette.Danger))
	})
}

func demoSpinning(log func(string)) {
	motion.Spinning(func() { ui.Icon(icon.Must("settings")).Style(s.Size(32, 32), s.AlignSelf(s.Start)) })
}

func demoOrbit(log func(string)) {
	motion.Orbit([]string{"star", "moon", "sun", "cloud"}, itself[string],
		func(glyph string) { ui.Icon(icon.Must(glyph)).Style(s.Size(16, 16)) }, motion.OrbitOptions{})
}
