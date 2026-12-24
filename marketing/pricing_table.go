package marketing

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PricingTableOptions word the table.
type PricingTableOptions struct {
	PlanWords
	// Yearly follows; it shows yearly prices.
	Yearly func() bool
}

// PricingTable shows plans, picked by ID; cue Tap.
func PricingTable[V ui.ListValue[Plan]](plans V, picked *ui.Signal[string], o PricingTableOptions) ui.Element {
	const bad = "marketing: PricingTable needs plans and a picked name among them"
	read := kit.List[Plan](plans)
	if read == nil || picked == nil {
		panic(bad)
	}
	id := func(p Plan) string { return p.ID }
	list := listed(read, id, func(all []Plan) {
		for _, p := range all {
			validPlan("PricingTable", p)
		}
		unique("PricingTable", column(all, func(p Plan) string { return p.Name }))
		if at := picked.Get(); len(all) == 0 || at != "" && !slices.Contains(column(all, id), at) {
			panic(bad)
		}
		kit.Unique(all, id, "marketing: PricingTable")
	})
	o.fill()
	root := ui.Box().BaseStyle(wrapping, s.Gap(12)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		list.each(func(id string, plan func() Plan) {
			ui.Column().Style(flexible, s.Basis(kit.Space(40))).Children(func() {
				planCard(plan, orZero(o.Yearly), func() bool { return picked.Get() == id }, o.PlanWords, func() {
					picked.Set(id)
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("PricingTable", "picked", "index", list.index(id))
				})
			})
		})
	})
}
