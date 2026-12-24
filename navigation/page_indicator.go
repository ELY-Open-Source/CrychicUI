package navigation

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/motion"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PageIndicatorOptions tune a PageIndicator.
type PageIndicatorOptions struct {
	// Back and Forth name the arrows.
	Back, Forth string
}

// PageIndicator shows "3 / 10" between arrows; digits roll.
func PageIndicator(label string, page *ui.Signal[int], n int, o PageIndicatorOptions) ui.Element {
	bad := fmt.Sprintf("navigation: PageIndicator %q needs pages and a current one", label)
	if label == "" || n < 1 || page == nil {
		panic(bad)
	}
	needs(func() bool { return valid(page.Get(), n) }, bad)
	def(&o.Back, "Previous page")
	def(&o.Forth, "Next page")
	root := ui.Row().BaseStyle(across, s.Gap(8)).Style(start).FocusGroup(ui.Horizontal).Label(label)
	step := func(by int) func() {
		return func() {
			page.Set(page.Peek() + by)
			root.SetChanged()
			kit.Log("PageIndicator", "moved", "page", page.Peek())
		}
	}
	return root.Children(func() {
		arrowButton(o.Back, mirrored("chevron-left", "chevron-right"), func() bool { return page.Get() == 0 }, sound.Tick, step(-1))
		ui.Row().BaseStyle(across, s.Gap(4)).Children(func() {
			motion.RollingDigits(func() int64 { return int64(page.Get() + 1) }).Style(s.FontSize(kit.Rem(1)))
			kit.Muted("/ " + strconv.Itoa(n))
		})
		arrowButton(o.Forth, mirrored("chevron-right", "chevron-left"), func() bool { return page.Get() == n-1 }, sound.Tick, step(1))
	})
}
