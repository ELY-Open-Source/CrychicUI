package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PagerOptions tune a Pager.
type PagerOptions struct {
	// Prev, Next name arrows; Format writes the page.
	Prev, Next, Format string
}

// Pager steps pages around "Page x of y".
func Pager(label string, page *ui.Signal[int], pages int, o PagerOptions) ui.Element {
	paged("Pager", label, page, pages)
	def(&o.Prev, "Previous")
	def(&o.Next, "Next")
	def(&o.Format, "Page %d of %d")
	root := ui.Row().BaseStyle(across, s.Gap(8)).Style(start).FocusGroup(ui.Horizontal).Label(label)
	step := func(by int) func() {
		return func() {
			page.Set(page.Peek() + by)
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("Pager", "paged", "page", page.Peek())
		}
	}
	return root.Children(func() {
		pageArrow(o.Prev, "chevron-left", func() bool { return page.Get() == 1 }, step(-1))
		kit.Numeric(func() string { return fmt.Sprintf(o.Format, page.Get(), pages) })
		pageArrow(o.Next, "chevron-right", func() bool { return page.Get() == pages }, step(1))
	})
}
