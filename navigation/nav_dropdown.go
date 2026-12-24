package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// NavDropdown is a link that opens a panel of sublinks.
func NavDropdown(label string, links []string, onPick func(link string), open *ui.Signal[bool]) ui.Element {
	if label == "" || len(links) == 0 || onPick == nil || open == nil {
		panic(fmt.Sprintf("navigation: NavDropdown %q needs links, a pick or -1, and open", label))
	}
	kit.Unique(links, same, who("NavDropdown", label))
	m := dropdown("NavDropdown", open)
	opener(m.Trigger, label, open.Get, true)
	popup(m, 44, func() {
		for i, l := range links {
			linkRow(m, l, func() {
				onPick(l)
				kit.Log("NavDropdown", "picked", "index", i)
			})
		}
	})
	return m.Trigger
}
