package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	planRow  = s.Of(s.Direction(s.Horizontal), s.NoShrink(true), s.Wrap(true), s.Align(s.Stretch), s.Gap(12))
	planBase = s.Of(stacked, s.Align(s.Stretch), s.Gap(8), s.Padding(16), s.MinWidth(160))
	planLook = s.Of(s.Grow(1), s.Basis(0), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.06)}),
		s.Hover(s.BorderColor(s.Palette.BorderStrong)),
		s.Checked(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.05))))
)

// Plan is a priced plan card's copy.
type Plan struct {
	ID, Name, Price, Period, Note string
}

func planID(it Plan) string { return it.ID }

// PlanChoice is plan radio cards with prices.
func PlanChoice[V ui.ListValue[Plan]](label string, plans V, selected *ui.Signal[string]) ui.Element {
	items := entries("PlanChoice", kit.List[Plan](plans), planID, func(it Plan) string { return it.Name }, func(it Plan) {
		if it.Price == "" {
			panic("choice: PlanChoice plans need a price")
		}
	})
	oneOf("PlanChoice needs a label and a valid selection", label, items, planID, selected)
	return picker(func() {
		kit.Log("PlanChoice", "selected", "index", place(items(), planID, selected.Peek()))
	}, func(heard func(ui.Element) ui.Element) {
		ui.For(items, planID, func(p Plan) {
			b := heard(ui.RadioBase(selected, p.ID)).Label(p.Name).Group().BaseStyle(planBase).Style(planLook, s.Radius(corner(0, 2)))
			kit.Lift(b).Children(func() {
				ui.Row().BaseStyle(across, s.Gap(8)).Children(func() {
					dot(func() bool { return selected.Get() == p.ID })
					ui.Text(p.Name).Style(bold)
				})
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(4)).Children(func() {
					ui.Text(p.Price).Style(s.FontSize(kit.Rem(1.8)), bold)
					if p.Period != "" {
						kit.Muted(p.Period).BaseStyle(s.Padding(0, 0, 4, 0))
					}
				})
				if p.Note != "" {
					kit.Muted(p.Note).Style(s.FontSize(kit.Rem(0.85)))
				}
			})
		})
	}).Label(label).BaseStyle(planRow).Style(s.Width(s.Fill))
}
