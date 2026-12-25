package data

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaginatedOptions tune a Paginated.
type PaginatedOptions struct {
	// Size is rows per page; zero gives 10.
	Size int
	// Of takes the page and the page count.
	Prev, Next, Of string
}

// Paginated pages a table from 0; pages cross-fade.
func Paginated[T any, K comparable, V ui.ListValue[T]](label string, cols []Column, items V, key func(T) K, cell func(item T, col int), page *ui.Signal[int], o PaginatedOptions) ui.Element {
	columns("Paginated", label, cols)
	name := who("Paginated", label)
	bad := name + " needs a row count, cells, a page and a size"
	if cell == nil || page == nil || o.Size < 0 {
		panic(bad)
	}
	if o.Size == 0 {
		o.Size = 10
	}
	f := follow(name, bad, items, key, nil)
	pages := func() int { return pageCount(len(f.all()), o.Size) }
	onPage(name, page, pages)
	def(&o.Prev, "Previous page")
	def(&o.Next, "Next page")
	def(&o.Of, "Page %d of %d")
	root := frame(label)
	return root.Children(func() {
		// The pager below is no part of the table.
		ui.Column().Style(filled).Role(ui.RoleTable).Label(label).Children(func() {
			head(slots(cols), nil)
			ui.DynamicOn(page.Get, func(at int) {
				ui.Column().Style(filled, fading).Children(func() {
					part := feed[T, K]{key, func() []T {
						all := f.all()
						return all[min(len(all), at*o.Size):min(len(all), (at+1)*o.Size)]
					}, f.places}
					part.rows(func(it T) { line(slots(cols), nil, func(col int) { cell(it, col) }).Style(tinting) })
				})
			})
		})
		ui.Box().BaseStyle(across, s.Justify(s.End), s.Gap(8), s.Padding(8, 12)).
			Style(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			kit.Numeric(func() string { return fmt.Sprintf(o.Of, page.Get()+1, pages()) }).Style(muted)
			pager(o.Prev, o.Next, page, pages, sound.Tick, func(to int) {
				root.SetChanged()
				kit.Log("Paginated", "page", "index", to)
			})
		})
	})
}

// pageCount is how many pages of size n rows fill.
func pageCount(n, size int) int { return max(1, (n+size-1)/size) }

// onPage panics while page is not among pages.
func onPage(name string, page *ui.Signal[int], pages func() int) {
	check := func() {
		if at, n := page.Get(), pages(); !valid(at, n) {
			panic(fmt.Sprintf("%s page %d is not among %d", name, at, n))
		}
	}
	ui.Untrack(func() bool { check(); return true })
	ui.Effect(check)
}
