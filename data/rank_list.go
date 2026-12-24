package data

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Ranked is a label and a value, zero or more.
type Ranked struct {
	ID, Label string
	Value     float64
}

// RankListOptions tune a RankList.
type RankListOptions struct {
	// Format prints a value; "%g" when empty.
	Format string
}

// RankList ranks rows with bars by value; bars grow.
func RankList[V ui.ListValue[Ranked]](label string, items V, o RankListOptions) ui.Element {
	name := who("RankList", label)
	bad := name + " needs items"
	if label == "" {
		panic(bad)
	}
	f := some(name, bad, items, func(r Ranked) string { return r.ID }, func(all []Ranked) {
		for _, r := range all {
			if !finite64(r.Value) || r.Value < 0 {
				panic(name + " values must be finite and not negative")
			}
		}
		unique("RankList", label, all, func(r Ranked) string { return r.Label })
	})
	def(&o.Format, "%g")
	top := ui.NewMemo(func() float64 {
		most := 0.0
		for _, r := range f.all() {
			most = max(most, r.Value)
		}
		return most
	})
	return ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleList).Label(label).Children(func() {
		f.each(func(id string, now func() Ranked) {
			place, title := f.place(id), func() string { return now().Label }
			row := ui.Row().BaseStyle(rowBase).Style(filled).Role(ui.RoleListItem)
			kit.Arrive(row, kit.From{Y: 8, Fade: 1}, f.after(id, 40*time.Millisecond)).Children(func() {
				kit.Numeric(func() string { return strconv.Itoa(place() + 1) }).Style(muted, s.Width(kit.Space(5)), kept)
				ui.Text(title).Style(s.Width(kit.Space(28)), kept, single)
				bar(title, func() float64 {
					if top.Get() == 0 {
						return 0
					}
					return now().Value / top.Get()
				}, func() s.Color { return s.Palette.Accent })
				kit.Numeric(func() string { return fmt.Sprintf(o.Format, now().Value) }).Style(s.Width(kit.Space(14)), kept, s.TextAlign(s.End))
			})
		})
	})
}
