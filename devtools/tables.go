package devtools

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Table is one database table; Size is in bytes.
type Table struct {
	Name       string
	Rows, Size int64
}

// TablesOptions word the panel; Row and Rows take a count.
type TablesOptions struct{ Title, Empty, Row, Rows string }

// Tables lists database tables with rows and size; cue Select.
func Tables[V ui.ListValue[Table]](tables V, selected *ui.Signal[string], o TablesOptions) ui.Element {
	def(&o.Title, "Tables")
	if selected == nil {
		panic(fmt.Sprintf("devtools: Tables %q needs a selection", o.Title))
	}
	read, name := listed[Table](tables), func(tb Table) string { return tb.Name }
	now := checked(func() []Table {
		all := read()
		for _, tb := range all {
			if tb.Rows < 0 || tb.Size < 0 {
				panic(fmt.Sprintf("devtools: Tables %q needs non-negative rows and size", tb.Name))
			}
		}
		unique("Tables", column(all, name))
		return all
	})
	def(&o.Empty, "No tables")
	def(&o.Row, "%s row")
	def(&o.Rows, "%s rows")
	largest := ui.NewMemo(func() (n int64) {
		for _, tb := range now.Get() {
			n = max(n, tb.Size)
		}
		return n
	})
	number := numbers()
	root := card(ui.RoleList)
	return root.Children(func() {
		kit.CardHead("database", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(len(now.Get())) }, s.Palette.Accent)
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			ui.Show(func() bool { return len(now.Get()) == 0 }, func() { empty("database", o.Empty) })
			arrive := kit.Stagger()
			rows(now.Get, name, func(k string, tb func() Table) {
				b := pickRow(root, "Tables", k, selected, place(now.Get, name, k)).BaseStyle(rowBase).Label(k)
				ink := func() s.Color {
					if selected.Get() == k {
						return s.Palette.Accent
					}
					return s.Palette.TextMuted
				}
				arrive(b).Children(func() {
					tile("table-2", ink, 8)
					ui.Column().BaseStyle(wordBase).Style(flexible).Children(func() {
						ui.Text(k).Style(mono, rem(0.8), bold, fullLine)
						kit.Muted(func() string {
							if tb().Rows == 1 {
								return fmt.Sprintf(o.Row, number(1))
							}
							return fmt.Sprintf(o.Rows, number(tb().Rows))
						}).Style(rem(0.7), fullLine)
					})
					ui.Column().BaseStyle(s.Width(72), s.Gap(3), s.Align(s.End)).Style(kept).Children(func() {
						typography.Bytes(func() int64 { return tb().Size }).Style(rem(0.72), kept)
						meter(k, func() float64 { return part(float64(tb().Size), float64(largest.Get())) }, ink, 1)
					})
				})
			})
		})
	})
}
