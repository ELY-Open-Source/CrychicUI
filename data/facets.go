package data

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FacetOption is an option and its count.
type FacetOption struct {
	ID, Label string
	Count     int
}

// Facet is a titled group of options.
type Facet struct {
	ID, Title string
	Options   []FacetOption
}

// Facets checks options; chosen holds option IDs.
func Facets[V ui.ListValue[Facet]](label string, facets V, chosen *ui.Set[string]) ui.Element {
	name := who("Facets", label)
	bad := name + " needs facets and a choice"
	if label == "" || chosen == nil {
		panic(bad)
	}
	optionID := func(op FacetOption) string { return op.ID }
	f := some(name, bad, facets, func(f Facet) string { return f.ID }, func(all []Facet) {
		var options []FacetOption
		for _, f := range all {
			for _, op := range f.Options {
				if op.Count < 0 {
					panic(name + " counts must not be negative")
				}
			}
			named("Facets", label, f.Options, func(op FacetOption) string { return op.Label })
			options = append(options, f.Options...)
		}
		named("Facets", label, all, func(f Facet) string { return f.Title })
		withIDs(name, options, optionID)
		kit.Unique(options, optionID, name)
	})
	root := ui.Column().BaseStyle(s.Gap(16)).Style(filled).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		f.each(func(_ string, now func() Facet) {
			ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() {
				kit.Muted(func() string { return now().Title }).Style(bold, rem(0.75))
				options := owned(name, bad, func() []FacetOption { return now().Options }, optionID, nil)
				options.each(func(id string, now func() FacetOption) {
					text := func() string { return now().Label }
					ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
						checkbox(text, func() bool { return chosen.Has(id) }, nil, func() {
							chosen.Toggle(id)
							root.SetChanged()
							kit.Log("Facets", "toggled", "on", chosen.PeekHas(id))
						})
						ui.Text(text).Style(restLine)
						motion.RollingDigits(func() int64 { return int64(now().Count) }).Style(rem(0.75), muted)
					})
				})
			})
		})
	})
}
