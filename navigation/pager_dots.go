package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PagerDotsOptions tune PagerDots.
type PagerDotsOptions struct {
	// Page names a dot; %d is its number.
	Page string
}

var dotBase = s.Of(line, s.Padding(4))

// PagerDots are dots for pages; the active one widens.
func PagerDots(label string, page *ui.Signal[int], n int, o PagerDotsOptions) ui.Element {
	bad := fmt.Sprintf("navigation: PagerDots %q needs two pages and a current one", label)
	if label == "" || n < 2 || page == nil {
		panic(bad)
	}
	needs(func() bool { return valid(page.Get(), n) }, bad)
	def(&o.Page, "Page %d")
	parts := ui.TabsBase(page)
	kit.OnChange(parts.List.Label(label), sound.Tick).OnChange(func() { kit.Log("PagerDots", "picked", "index", page.Peek()) })
	return parts.List.BaseStyle(tabsBase).Style(start).Children(func() {
		for i := range n {
			parts.Tab().Label(fmt.Sprintf(o.Page, i+1)).BaseStyle(dotBase).Children(func() {
				pip(func() bool { return page.Get() == i })
			})
		}
	})
}
