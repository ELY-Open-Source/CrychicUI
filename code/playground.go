package code

import (
	"fmt"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// PlaygroundOptions tune a Playground.
type PlaygroundOptions struct {
	Run, Empty, Output string
	// Heights of the editor and output; zero gives defaults.
	Height, OutputHeight float32
}

var outputHead = s.Of(across, s.Padding(6, 12))

// Playground is an editor, Run and output; cue Tap.
func Playground(label string, st *editor.State, output *ui.Signal[string], onRun func(code string), o PlaygroundOptions) ui.Element {
	if label == "" || st == nil || output == nil || onRun == nil {
		panic(fmt.Sprintf("code: Playground %q needs an editor, output and run callback", label))
	}
	def(&o.Run, "Run")
	def(&o.Empty, "Run to see output")
	def(&o.Output, "Output")
	height, below := size("Playground", o.Height, 64), size("Playground", o.OutputHeight, 40)
	root := ui.Column().Style(editorCard, rounded()).Role(ui.RoleGroup).Label(label)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		codeHeader(label, "", func() {
			action(o.Run, "play", primary, func() {
				src := st.Buffer.String()
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("Playground", "run", "runes", utf8.RuneCountInString(src))
				onRun(src)
			})
		})
		editor.View(st).Style(fill, fixed, s.Height(height))
		watchEditor(root, st, "Playground")
		ui.Column().Style(fill, fixed, clip, inverse, s.Height(below)).Children(func() {
			ui.Row().BaseStyle(outputHead).Style(fill, fixed, s.BorderWidth(0, 0, 1, 0), fgFaint).Children(func() {
				ui.Text(o.Output).Style(bold, s.TextColor(s.Palette.InverseText.Alpha(0.6)), font(0.7))
			})
			// Keyed by output: a new run fades in.
			ui.DynamicOn(output.Get, func(out string) {
				if out == "" {
					ui.Text(o.Empty).BaseStyle(s.Padding(8, 12)).Style(mono, s.TextColor(s.Palette.InverseText.Alpha(0.5)), font(0.8))
					return
				}
				ui.ScrollView().Style(fill, s.Grow(1), s.MinHeight(0), s.PaddingX(kit.Space(3)), s.PaddingY(kit.Space(2))).
					Focusable().FocusRingOffset(-2).Label(o.Output).Children(func() {
					kit.Arrive(ui.Text(out).Style(mono, font(0.8)), kit.From{Y: 4, Fade: 1}, 0)
				})
			})
		})
	})
}
