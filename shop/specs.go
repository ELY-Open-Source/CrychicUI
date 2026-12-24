package shop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpecRow is one specification name and value.
type SpecRow struct {
	ID, Name, Value string
}

// SpecGroup is one specification group; Icon is a Lucide name.
type SpecGroup struct {
	ID, Name, Icon string
	Rows           []SpecRow
}

var specRow = s.Of(topRow, s.Gap(12), s.Padding(6, 0))

// Specs shows specification rows under group headings.
func Specs[V ui.ListValue[SpecGroup]](groups V) ui.Element {
	const text = "shop: Specs needs groups"
	read := kit.List[SpecGroup](groups)
	if read == nil {
		panic(text)
	}
	list := listed(read, func(g SpecGroup) string { return g.ID }, "shop: Specs", func(all []SpecGroup) {
		if len(all) == 0 {
			panic(text)
		}
		for _, g := range all {
			if g.Name == "" || len(g.Rows) == 0 {
				panic(fmt.Sprintf("shop: Specs group %q needs a name and rows", g.Name))
			}
			for _, r := range g.Rows {
				if r.Name == "" || r.Value == "" {
					panic(fmt.Sprintf("shop: Specs group %q row %q needs a name and value", g.Name, r.Name))
				}
			}
		}
	})
	return card(8).Role(ui.RoleGroup).Children(func() {
		stagger := kit.Stagger()
		list.each(func(id string, g func() SpecGroup) {
			section := ui.Column().BaseStyle(s.Padding(12)).Style(filled, below, lastEdge(list.last(id)))
			stagger(section).Children(func() { specGroup(g) })
		})
	})
}

func specGroup(g func() SpecGroup) {
	ui.Row().BaseStyle(row, s.Gap(8), s.Padding(0, 0, 6, 0)).Style(filled).Children(func() {
		ui.DynamicOn(func() string { return g().Icon }, func(mark string) {
			if mark != "" {
				glyph(mark, 16).Style(s.TextColor(s.Palette.Accent))
			}
		})
		ui.Text(func() string { return g().Name }).Style(bold, kept)
	})
	list := listed(func() []SpecRow { return g().Rows }, func(r SpecRow) string { return r.ID },
		fmt.Sprintf("shop: Specs group %q", ui.Untrack(g).Name), func([]SpecRow) {})
	list.each(func(_ string, r func() SpecRow) {
		ui.Row().BaseStyle(specRow).Style(filled, above, s.BorderColor(s.Palette.Border.Alpha(0.6))).Children(func() {
			kit.Muted(func() string { return r().Name }).BaseStyle(s.Width(128)).Style(size(0.8), kept)
			ui.Text(func() string { return r().Value }).Style(size(0.85), rest)
		})
	})
}
