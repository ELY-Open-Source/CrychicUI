package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	diffBase     = s.Of(row, s.Gap(8))
	deletedLook  = s.Of(s.TextColor(s.Palette.Danger), s.Strikethrough(true))
	insertedLook = s.TextColor(s.Palette.Success)
)

// DiffText shows deleted and inserted text with changing fades.
func DiffText[D, I ui.StringValue](deleted D, inserted I) ui.Element {
	need("DiffText", "", "deleted", deleted)
	need("DiffText", deleted, "inserted", inserted)
	return ui.Row().BaseStyle(diffBase).Style(hugged).Children(func() {
		// An empty text keeps a box to fade in.
		room := s.Of(s.MinWidth(1), s.MinHeight(kit.Rem(1)))
		crossFade(ui.Text(deleted)).Style(room, deletedLook)
		crossFade(ui.Text(inserted)).Style(room, insertedLook)
	})
}
