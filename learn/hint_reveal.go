package learn

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HintRevealOptions word the card and its button.
type HintRevealOptions struct{ Title, Ask, Note string }

// HintReveal keeps a hint hidden until asked; cue Open.
func HintReveal[H ui.StringValue](hint H, shown *ui.Signal[bool], o HintRevealOptions) ui.Element {
	read := str(hint)
	now := ui.NewMemo(func() string {
		text := read()
		if shown == nil || blank(text) {
			panic(fmt.Sprintf("learn: HintReveal %q needs a hint and a state", text))
		}
		return text
	})
	ui.Effect(func() { now.Get() })
	def(&o.Title, "Hint")
	def(&o.Ask, "Show hint")
	def(&o.Note, "Try once more before you look.")
	root := card(stackBase).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(10)).Style(filled).Children(func() {
			tile("lightbulb", s.Palette.Warning, 9).Style(eased, s.When(shown, s.Background(s.Palette.Warning.Alpha(0.28))))
			ui.Text(o.Title).Style(rem(0.9), bold, restLine)
		})
		ui.Show(shown, func() {
			kit.Arrive(ui.Text(now).Style(rem(0.88), filled), kit.From{Y: 8, Fade: 1}, 0)
		}, func() {
			hiddenLines()
			kit.Muted(o.Note).Style(rem(0.76), filled)
			b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Justify(s.Center), s.Gap(6), s.Padding(8, 16)).Style(quietLook)).Label(o.Ask)
			b.Children(func() {
				glyph("eye", 14)
				ui.Text(o.Ask).Style(rem(0.82), bold, kept)
			})
			b.OnClick(func() {
				if shown.Peek() {
					return
				}
				shown.Set(true)
				root.SetChanged()
				sound.Play(sound.Open)
				kit.Log("HintReveal", "revealed")
			})
		})
	})
}

// hiddenLines stand in for the hint.
func hiddenLines() {
	line := blend(s.Palette.SurfaceHover, s.Palette.Border, 0.3)
	ui.Column().BaseStyle(s.Gap(8)).Style(filled).Children(func() {
		arrive := kit.Stagger()
		for _, share := range []float32{1, 0.82, 0.55} {
			arrive(ui.Row().Style(filled)).Children(func() {
				ui.Box().BaseStyle(s.Height(10)).Style(s.Width(s.Percent(100*share)), round, s.Background(line))
			})
		}
	})
}
