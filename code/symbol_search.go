package code

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SymbolSearchOptions word the field, the empty state and the count.
type SymbolSearchOptions struct {
	Placeholder, Empty string
	// Count words the tally, "%d" taking shown then total.
	Count string
	// Line words a line, "%d" taking the number.
	Line string
}

var countBase = s.Of(across, s.Padding(6, 12))

// SymbolSearch filters symbols as typed, marking the match; cue Select.
func SymbolSearch[V ui.ListValue[Symbol]](label string, symbols V, query, chosen *ui.Signal[string], o SymbolSearchOptions) (root, field ui.Element) {
	bad := fmt.Sprintf("code: SymbolSearch %q needs symbols, a query and a choice or -1", label)
	read := kit.List[Symbol](symbols)
	if label == "" || read == nil || query == nil || chosen == nil {
		panic(bad)
	}
	items := func() []Symbol {
		now := read()
		if len(now) == 0 {
			panic(bad)
		}
		for _, sym := range now {
			if sym.Kind >= symbolKindCount || sym.Name == "" || sym.Line < 1 {
				panic(fmt.Sprintf("code: SymbolSearch %q needs a kind, a name and a line in every symbol", label))
			}
		}
		kit.Unique(now, symbolID, fmt.Sprintf("code: SymbolSearch %q", label))
		return now
	}
	oneOf(bad, items, symbolID, chosen, true)
	def(&o.Placeholder, "Search symbols")
	def(&o.Empty, "No symbols match")
	def(&o.Count, "%d of %d")
	def(&o.Line, ":%d")
	hits := matching(items, query, func(sym Symbol) string { return sym.Name })
	root = kit.Card().Style(fill).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		field = searchField(root, query, o.Placeholder)
		ui.Column().BaseStyle(listBase).Style(fill).FocusGroup(ui.Vertical).Role(ui.RoleList).Children(func() {
			arrive := kit.Stagger()
			ui.For(hits, symbolID, func(sym Symbol) {
				b, _ := option(sym.Name, chosen, sym.ID, rowPad, s.Palette.Accent.Alpha(0.12), func() {
					choose(root, "SymbolSearch", "selected", chosen, sym.ID, sound.Select, items, symbolID)
				})
				arrive(b).Children(func() {
					ui.Row().BaseStyle(rowFace).Style(fill).Children(func() {
						kindBadge(sym.Kind)
						markedText(sym.Name, query)
						kit.Muted(fmt.Sprintf(o.Line, sym.Line)).Style(hintMono, font(0.75))
					})
				})
			})
			ui.Show(func() bool { return len(hits()) == 0 }, func() { nothing("search-x", o.Empty) })
		})
		ui.Row().BaseStyle(countBase).Style(fill, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			kit.Numeric(func() string { return fmt.Sprintf(o.Count, len(hits()), len(items())) }).Style(muted, font(0.75))
		})
	})
	return root, field
}
