package social

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PostActionsOptions are the post action labels.
type PostActionsOptions struct{ Like, Comment, Share, Save string }

// PostActions toggles like and save, comment and share; cue Pop.
func PostActions(state *ui.Signal[PostState], o PostActionsOptions) ui.Element {
	if state == nil {
		panic("social: PostActions needs state")
	}
	def(&o.Like, "Like")
	def(&o.Comment, "Comment")
	def(&o.Share, "Share")
	def(&o.Save, "Save")
	root := ui.Box().BaseStyle(across, s.Gap(4), s.Justify(s.SpaceBetween)).Style(filled).Role(ui.RoleGroup)
	never := func() bool { return false }
	return root.Children(func() {
		for _, action := range []struct {
			id, label, mark string
			on              func() bool
			ink             s.Color
		}{
			{"like", o.Like, "heart", func() bool { return state.Get().Liked }, s.Palette.Danger},
			{"comment", o.Comment, "message-circle", never, s.Palette.Accent},
			{"share", o.Share, "repeat-2", never, s.Palette.Success},
			{"save", o.Save, "bookmark", func() bool { return state.Get().Saved }, s.Palette.Accent},
		} {
			b := ui.ButtonBase().BaseStyle(buttonRow, s.Gap(6), s.Padding(6, 10)).Label(action.label).Checked(action.on)
			kit.Press(b.Style(round, tinted(action.on, action.ink, 0.1))).Children(func() {
				ui.Show(action.on, func() { kit.Arrive(glyph(action.mark, 16), kit.From{Scale: 1.5, Fade: 0.5}, 0) }, func() { glyph(action.mark, 16) })
				ui.Text(action.label).Style(size(0.8), bold, kept)
			})
			kit.OnClick(b, sound.Pop, func() {
				was := state.Peek()
				next := was
				switch action.id {
				case "like":
					next.Liked = !next.Liked
				case "save":
					next.Saved = !next.Saved
				default:
					next.Action = action.id
				}
				state.Set(next)
				kit.Log("PostActions", "action", "id", action.id)
				if next != was {
					root.SetChanged()
				}
			})
		}
	})
}
