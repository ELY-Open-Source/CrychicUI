package agent

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Model is one choice of a ModelPicker.
type Model struct {
	ID, Name, Description, Speed, Cost string
}

var modelBase = s.Of(across, s.Gap(12), s.Padding(8, 10))

// ModelPicker lists models with speed and cost tags.
func ModelPicker[V ui.ListValue[Model]](label string, models V, selected *ui.Signal[string]) ui.Element {
	missing := fmt.Sprintf("agent: ModelPicker %q needs a label, models and a choice or -1", label)
	read, id := kit.List[Model](models), func(m Model) string { return m.ID }
	if label == "" || read == nil || selected == nil {
		panic(missing)
	}
	choices := listed(read, id, fmt.Sprintf("agent: ModelPicker %q", label), func(all []Model) {
		if len(all) == 0 || !offers(all, id, selected.Get()) {
			panic(missing)
		}
		seen := map[string]bool{}
		for _, m := range all {
			if m.Name == "" || seen[m.Name] {
				panic(fmt.Sprintf("agent: ModelPicker %q models need unique names", label))
			}
			seen[m.Name] = true
		}
	})
	root := ui.Column().BaseStyle(s.Gap(2), s.Padding(4)).Style(panel, rounded()).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		arrive := staggered(kit.From{Y: 6, Fade: 1}, 0, 30*time.Millisecond)
		choices.each(func(id string, model func() Model) {
			arrive(modelRow(model, func() bool { return selected.Get() == id })).OnClick(func() {
				if selected.Peek() == id {
					return
				}
				selected.Set(id)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("ModelPicker", "selected", "index", choices.index(id))
			})
		})
	})
}

// modelRow is a model's name, tags, description and check.
func modelRow(model func() Model, on func() bool) ui.Element {
	name := func() string { return model().Name }
	b := kit.Press(ui.ButtonBase().BaseStyle(modelBase).Style(filled, chosen, rounded()).Label(name).Checked(on))
	return b.Children(func() {
		tile("sparkles", pick(on, s.Palette.Accent, s.Palette.TextMuted), 8)
		ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
			ui.Row().BaseStyle(across, s.Gap(6)).Children(func() {
				ui.Text(name).Style(bold, oneLine)
				for _, word := range []func() string{func() string { return model().Speed }, func() string { return model().Cost }} {
					ui.Show(func() bool { return word() != "" }, func() { tag(word) })
				}
			})
			ui.Show(func() bool { return model().Description != "" }, func() {
				note(func() string { return model().Description }, 0.8).Style(oneLine)
			})
		})
		glyph("check").Style(accent, s.Opacity(0), s.When(on, s.Opacity(1)), snappy)
	})
}
