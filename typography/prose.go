package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Prose spaces long-form paragraphs and fades in.
func Prose[V ui.ListValue[Item]](paragraphs V) ui.Element {
	need("Prose", "", "paragraphs", paragraphs)
	root := ui.Column().BaseStyle(s.Gap(16)).Style(filled).Children(func() {
		each("Prose", kit.List[Item](paragraphs), itemID, func(at func() place[Item], _ int) {
			crossFade(ui.Text(func() string { return at().item.Text }))
		})
	})
	return kit.Arrive(root, kit.From{Fade: 1}, 0)
}
