package data

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TableFooterOptions tune a TableFooter.
type TableFooterOptions struct {
	// Sizes offered; nil gives 10, 25, 50.
	Sizes []int
	// Range takes first, last and total rows.
	Rows, Range, Prev, Next string
}

// TableFooter picks page size and pages from 0.
func TableFooter(total func() int, page, size *ui.Signal[int], o TableFooterOptions) ui.Element {
	if o.Sizes == nil {
		o.Sizes = []int{10, 25, 50}
	}
	bad := "data: TableFooter needs a total, a page and an offered size"
	if total == nil || page == nil || size == nil {
		panic(bad)
	}
	needs(bad, func() bool { return total() >= 0 && slices.Contains(o.Sizes, size.Get()) })
	var names []string
	for _, n := range o.Sizes {
		if n <= 0 {
			panic(fmt.Sprintf("data: TableFooter size %d is not positive", n))
		}
		names = append(names, strconv.Itoa(n))
	}
	pages := func() int { return pageCount(total(), size.Get()) }
	onPage("data: TableFooter", page, pages)
	def(&o.Rows, "Rows per page")
	def(&o.Range, "%d–%d of %d")
	def(&o.Prev, "Previous page")
	def(&o.Next, "Next page")
	pick := mirror(func() string { return strconv.Itoa(size.Get()) })
	root := ui.Row().BaseStyle(across, s.Justify(s.End), s.Gap(16), s.Padding(8, 12)).Style(filled)
	return root.Children(func() {
		kit.Muted(o.Rows)
		choice.Dropdown(o.Rows, names, pick).OnChange(func() {
			page.Set(0)
			size.Set(o.Sizes[slices.Index(names, pick.Peek())])
			root.SetChanged()
			kit.Log("TableFooter", "size", "rows", size.Peek())
		})
		kit.Numeric(func() string {
			at, by, all := page.Get(), size.Get(), total()
			return fmt.Sprintf(o.Range, min(all, at*by+1), min(all, (at+1)*by), all)
		}).Style(muted)
		pager(o.Prev, o.Next, page, pages, sound.Tap, func(to int) {
			root.SetChanged()
			kit.Log("TableFooter", "page", "index", to)
		})
	})
}
