package input

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MultiCombo adds chosen items as removable chips.
func MultiCombo(label string, chosen *ui.Signal[[]string], options []string) ui.Element {
	if chosen == nil || len(options) == 0 {
		panic("input: MultiCombo needs chosen items and options")
	}
	kit.Unique(options, func(option string) string { return option }, fmt.Sprintf("input: MultiCombo %q", label))
	c := ui.Current()
	draft := ui.NewSignal("")
	root := stack(8)
	return root.Children(func() {
		ui.Show(has(chosen), func() {
			wrapped().Children(func() {
				each(chosen, func(i int) {
					text := func() string { return item(chosen, i) }
					ui.Box().BaseStyle(chipBase).Style(chipLook).Children(func() {
						ui.Text(text)
						remove := ui.ButtonBase().Label(func() string { return "Remove " + text() }).
							BaseStyle(buttonBase).Style(s.TextColor(s.Palette.Accent))
						kit.OnClick(kit.Press(remove), sound.Delete, func() {
							drop(chosen, i)
							root.SetChanged()
							kit.Log("MultiCombo", "removed", "count", len(chosen.Peek()))
						}).Children(func() { ui.Text("×") })
					})
				})
			})
		})
		combo := ui.Combobox(draft, options)
		combo.Label(label).Style(filled)
		combo.OnChange(func() {
			if !slices.Contains(options, draft.Peek()) {
				return
			}
			push(chosen, draft.Peek())
			// The field sees the choice first, then empties.
			c.Post(func() { draft.Set("") })
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("MultiCombo", "added", "count", len(chosen.Peek()))
		})
	})
}
