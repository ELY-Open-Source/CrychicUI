package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	imageBase  = s.Of(stacked, s.Align(s.Center), s.Gap(6))
	imageFrame = s.Of(quickly, s.BorderWidth(2), s.BorderColor(s.Transparent), s.GroupHover(s.BorderColor(s.Palette.Border)))
	imageOn    = s.Of(s.BorderColor(s.Palette.Accent), s.GroupHover(s.BorderColor(s.Palette.Accent)))
)

// ImageItem is a labeled picture tile.
type ImageItem struct {
	ID, Label string
	Image     ui.ImageSource
}

func imageID(it ImageItem) string { return it.ID }

// ImageChoice is picture tiles; the chosen one rings.
func ImageChoice[V ui.ListValue[ImageItem]](label string, list V, selected *ui.Signal[string]) ui.Element {
	items := entries("ImageChoice", kit.List[ImageItem](list), imageID, func(it ImageItem) string { return it.Label }, func(it ImageItem) {
		if it.Image == nil {
			panic("choice: ImageChoice items need images")
		}
	})
	oneOf("ImageChoice needs a label and a valid selection", label, items, imageID, selected)
	return picker(func() {
		kit.Log("ImageChoice", "selected", "index", place(items(), imageID, selected.Peek()))
	}, func(heard func(ui.Element) ui.Element) {
		ui.For(items, imageID, func(it ImageItem) {
			b := heard(ui.RadioBase(selected, it.ID)).Label(it.Label).Group().BaseStyle(imageBase)
			kit.Press(b).Children(func() {
				ui.Box().BaseStyle(s.Padding(2)).Style(imageFrame, s.Radius(corner(1, 0)),
					s.When(func() bool { return selected.Get() == it.ID }, imageOn)).Children(func() {
					ui.Box().BaseStyle(s.Size(96, 64)).Style(s.Radius(kit.Radius(1)), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).Children(func() {
						ui.Image(func() ui.ImageSource { return it.Image }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
					})
				})
				ui.Text(it.Label).Style(s.FontSize(kit.Rem(0.85)))
			})
		})
	}).Label(label).BaseStyle(wrapped, s.Gap(12))
}
