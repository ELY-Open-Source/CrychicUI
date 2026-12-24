package typography

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Definition pairs a term with its description.
type Definition struct {
	// ID stays the same for the life of a definition.
	ID                string
	Term, Description string
}

func definitionID(d Definition) string { return d.ID }

var definitionRow = s.Of(row, s.Gap(12))

// DefinitionList fades term and description rows in.
func DefinitionList[V ui.ListValue[Definition]](items V) ui.Element {
	need("DefinitionList", "", "items", items)
	return ui.Column().BaseStyle(s.Gap(12)).Style(filled).Children(func() {
		each("DefinitionList", kit.List[Definition](items), definitionID, func(at func() place[Definition], i int) {
			line := ui.Row().BaseStyle(definitionRow)
			kit.Arrive(line, kit.From{Fade: 1}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Text(func() string { return at().item.Term }).Style(bold, s.Width(kit.Rem(10)))
				crossFade(ui.Text(func() string { return at().item.Description })).Style(s.Grow(1))
			})
		})
	})
}
