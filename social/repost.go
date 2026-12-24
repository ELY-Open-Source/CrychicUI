package social

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RepostOptions word the trigger and menu; hints are optional.
type RepostOptions struct{ Repost, Quote, RepostHint, QuoteHint string }

// Repost chooses repost or quote from a menu; cue Pop.
func Repost(action *ui.Signal[string], o RepostOptions) ui.Element {
	if action == nil {
		panic("social: Repost needs action state")
	}
	def(&o.Repost, "Repost")
	def(&o.Quote, "Quote")
	def(&o.RepostHint, "Share it with your followers")
	def(&o.QuoteHint, "Add your thoughts")
	open := ui.NewSignal(false)
	lively := func() bool { return open.Get() || action.Get() != "" }
	root := ui.Column().BaseStyle(s.Gap(6), s.Align(s.Start)).Role(ui.RoleGroup)
	return root.Children(func() {
		b := ui.ButtonBase().BaseStyle(buttonRow, s.Gap(6), s.Padding(6, 12)).Label(o.Repost).Checked(open)
		green := s.Of(s.Background(s.Palette.Success.Alpha(0.12)), s.TextColor(s.Palette.Success))
		kit.Press(b.Style(round, muted, s.Background(s.Palette.Background), s.Hover(green), s.When(lively, green))).Children(func() {
			ui.Box().Style(kept).Children(func() {
				ui.DynamicOn(action.Get, func(string) { turn(glyph("repeat-2", 16), -180, 0.6, 0) })
			})
			ui.Text(o.Repost).Style(size(0.82), bold, kept)
		})
		kit.OnClick(b, sound.Pop, func() {
			open.Set(!open.Peek())
			kit.Log("Repost", "menu", "open", open.Peek())
		})
		ui.Column().Children(func() {
			ui.Show(open, func() {
				ui.Column().BaseStyle(s.Width(256), s.Padding(4)).
					Style(edge, s.Radius(kit.Radius(1)), s.Background(s.Palette.Background), floating, kit.Enter).Children(func() {
					repostChoice(root, action, open, "repost", o.Repost, o.RepostHint, "repeat-2")
					repostChoice(root, action, open, "quote", o.Quote, o.QuoteHint, "pen-line")
				})
			})
		})
	})
}

func repostChoice(root ui.Element, action *ui.Signal[string], open *ui.Signal[bool], id, label, hint, mark string) {
	on := is(action, id)
	b := ui.ButtonBase().BaseStyle(across, s.Gap(10), s.Padding(8)).Label(label).Checked(on)
	kit.Press(b.Style(filled, lit, s.Radius(kit.Radius(1)))).Children(func() {
		ui.Box().BaseStyle(centered, s.Size(32)).Style(kept, round, s.Background(s.Palette.Success.Alpha(0.12)), s.TextColor(s.Palette.Success)).
			Children(func() { glyph(mark, 16) })
		ui.Column().Style(flexible).Children(func() {
			ui.Text(label).Style(size(0.85), bold, fullLine)
			kit.Muted(hint).Style(size(0.72), fullLine)
		})
		ui.Show(on, func() {
			kit.Arrive(glyph("check", 14).Style(s.TextColor(s.Palette.Success)), kit.From{Scale: 0.4, Fade: 1}, 0)
		})
	})
	kit.OnClick(b, sound.Pop, func() {
		was := action.Peek()
		action.Set(id)
		open.Set(false)
		kit.Log("Repost", "selected", "id", id)
		if was != id {
			root.SetChanged()
		}
	})
}
