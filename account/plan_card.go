package account

import (
	"fmt"
	"reflect"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Plan is one billing plan; Period and Note are optional.
type Plan struct {
	Name, Price, Period, Note string
	Features                  []string
}

// PlanCardOptions word the card.
type PlanCardOptions struct{ Current, Change string }

// PlanCard shows the current plan with change; cue Tap.
func PlanCard[C ui.BoolValue](plan func() Plan, current C, onChange func(), o PlanCardOptions) ui.Element {
	const bad = "account: PlanCard %q needs a name, price and state"
	on := flag(current)
	if plan == nil || onChange == nil || on == nil {
		name := ""
		if plan != nil {
			name = ui.Untrack(plan).Name
		}
		panic(fmt.Sprintf(bad, name))
	}
	def(&o.Current, "Current plan")
	def(&o.Change, "Change plan")
	at := ui.NewMemoFunc(func() Plan {
		p := plan()
		if p.Name == "" || p.Price == "" {
			panic(fmt.Sprintf(bad, p.Name))
		}
		for _, feature := range p.Features {
			if feature == "" {
				panic(fmt.Sprintf("account: PlanCard %q feature must not be empty", p.Name))
			}
		}
		return p
	}, func(a, b Plan) bool { return reflect.DeepEqual(a, b) })
	root := card(formBase).Style(eased, s.When(on, s.BorderColor(s.Palette.Accent)))
	return root.Children(func() {
		ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			tile(always("sparkles"), always(s.Palette.Accent), 9)
			ui.Text(func() string { return at.Get().Name }).Style(size(1.05), bold, s.Grow(1), single)
			ui.Show(on, func() { kit.Chip(o.Current, s.Palette.Accent) })
		})
		ui.Column().BaseStyle(s.Gap(2)).Style(filled).Children(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(4)).Children(func() {
				kit.Numeric(func() string { return at.Get().Price }).Style(size(1.9), bold, kept)
				kit.Muted(func() string { return at.Get().Period }).BaseStyle(s.Padding(0, 0, 4, 0)).Style(muted, size(0.85), kept).
					Hidden(func() bool { return at.Get().Period == "" })
			})
			kit.Muted(func() string { return at.Get().Note }).Style(size(0.78), filled).
				Hidden(func() bool { return at.Get().Note == "" })
		})
		ui.Column().BaseStyle(s.Gap(8)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			ui.For(func() []feature { return numbered(at.Get().Features) }, func(f feature) int { return f.at }, func(f feature) {
				stagger(ui.Row().BaseStyle(row, s.Gap(8)).Style(filled)).Children(func() {
					disc(5, 0.14, s.Palette.Success).Children(func() { glyph("check", 12) })
					ui.Text(f.text).Style(size(0.85), rest)
				})
			})
		})
		kit.OnClick(outline(o.Change, o.Change, "arrow-right-left", s.Palette.Text).Style(filled), sound.Tap, func() {
			kit.Log("PlanCard", "change")
			onChange()
		})
	})
}

// feature goes by its place, as texts may repeat.
type feature struct {
	at   int
	text string
}

func numbered(texts []string) []feature {
	out := make([]feature, len(texts))
	for i, text := range texts {
		out[i] = feature{i, text}
	}
	return out
}
