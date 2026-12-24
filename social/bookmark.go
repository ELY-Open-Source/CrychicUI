package social

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BookmarkOptions are the bookmark labels.
type BookmarkOptions struct{ Save, Saved string }

// Bookmark toggles saved state; cue Toggle.
func Bookmark(saved *ui.Signal[bool], o BookmarkOptions) ui.Element {
	if saved == nil {
		panic("social: Bookmark needs state")
	}
	def(&o.Save, "Save")
	def(&o.Saved, "Saved")
	label := pick(saved.Get, o.Saved, o.Save)
	accent := s.Palette.Accent
	root := ui.ButtonBase().BaseStyle(buttonRow, s.Gap(6), s.Padding(6, 12)).Label(label).Checked(saved)
	kit.Press(root.Style(round, s.AlignSelf(s.Start), s.BorderWidth(1), lit, s.BorderColor(hue(saved.Get, accent.Alpha(0.5), s.Palette.Border)),
		s.TextColor(hue(saved.Get, accent, s.Palette.Text)), s.When(saved, s.Background(accent.Alpha(0.12)), s.Hover(s.Background(accent.Alpha(0.12))))))
	root.Children(func() {
		ui.Show(saved, func() {
			kit.Arrive(glyph("bookmark-check", 16), kit.From{Y: -spaces(2), Scale: 1.4, Fade: 1}, 0)
		}, func() { glyph("bookmark", 16) })
		ui.Text(label).ContentTransition(ui.ContentTransition{}).Style(size(0.82), bold, kept)
	})
	return kit.OnClick(root, sound.Toggle, func() {
		saved.Set(!saved.Peek())
		kit.Log("Bookmark", "saved", "on", saved.Peek())
		root.SetChanged()
	})
}
