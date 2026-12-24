package typography

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var listRow = s.Of(row, s.Gap(8))

// BulletList staggers bulleted items into view.
func BulletList[V ui.ListValue[Item]](items V) ui.Element {
	need("BulletList", "", "items", items)
	return listed("BulletList", kit.List[Item](items), func(func() place[Item]) { kit.Muted("•") })
}

// listed is a column of items, each behind its mark.
func listed(component string, items func() []Item, mark func(at func() place[Item])) ui.Element {
	return ui.Column().BaseStyle(s.Gap(8)).Style(filled).Children(func() {
		each(component, items, itemID, func(at func() place[Item], i int) {
			line := ui.Row().BaseStyle(listRow)
			kit.Arrive(line, kit.From{Y: 4, Fade: 1}, time.Duration(i)*40*time.Millisecond).Children(func() {
				mark(at)
				crossFade(ui.Text(func() string { return at().item.Text }))
			})
		})
	})
}
