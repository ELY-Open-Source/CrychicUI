package account

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AvatarEditorOptions word the card.
type AvatarEditorOptions struct{ Title, Hint, Change, Remove string }

// AvatarEditor changes or removes an avatar; cue Pop.
func AvatarEditor(image *ui.Signal[ui.ImageSource], onChange func(), o AvatarEditorOptions) ui.Element {
	if image == nil || onChange == nil {
		panic("account: AvatarEditor needs image and change state")
	}
	def(&o.Title, "Profile photo")
	def(&o.Hint, "PNG or JPG, at least 400 × 400 px.")
	def(&o.Change, "Change")
	def(&o.Remove, "Remove")
	has := func() bool { return image.Get() != nil }
	root := card(row, s.Wrap(true), s.Gap(16), s.Padding(16)).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Box().BaseStyle(s.Size(72, 72)).Style(kept).Children(func() {
			ui.DynamicOn(has, func(has bool) {
				face := ui.Box().BaseStyle(middle).Style(whole, pill, s.Overflow(s.Clip), s.TextColor(s.Palette.Accent),
					s.Background(s.Palette.Accent.Alpha(0.12)), s.BorderWidth(kit.Space(0.75)), s.BorderColor(s.Palette.Background))
				kit.Arrive(face, kit.From{Scale: 0.8, Fade: 1}, 0).Children(func() {
					if has {
						ui.Image(image).Fit(ui.Cover).Style(whole)
					} else {
						glyph("user-round", 32)
					}
				})
			})
			ui.Box().BaseStyle(middle, s.Size(28, 28)).Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0), pill,
				s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderWidth(kit.Space(0.5)),
				s.BorderColor(s.Palette.Background)).Children(func() { glyph("camera", 14) })
		})
		ui.Column().BaseStyle(s.Gap(10), s.MinWidth(160)).Style(s.Grow(1)).Children(func() {
			ui.Column().BaseStyle(s.Gap(2)).Style(filled).Children(func() {
				ui.Text(o.Title).Style(size(0.95), bold, filled)
				kit.Muted(o.Hint).Style(size(0.78), filled)
			})
			ui.Row().BaseStyle(row, s.Wrap(true), s.Gap(8)).Children(func() {
				upload := outline(o.Change, o.Change, "upload", s.Palette.Text)
				kit.OnClick(upload, sound.Pop, func() {
					kit.Log("AvatarEditor", "change")
					onChange()
				})
				b := outline(o.Remove, o.Remove, "trash-2", s.Palette.Danger).Disabled(func() bool { return !has() })
				kit.OnClick(b, sound.Pop, func() {
					image.Set(nil)
					if b.Focused() {
						upload.Focus() // Remove turns off under the focus
					}
					root.SetChanged()
					kit.Log("AvatarEditor", "removed")
				})
			})
		})
	})
}
