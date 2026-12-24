package input

import (
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var optionLook = s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))

// ComboField is a styled combobox with a scaling popup.
func ComboField(label string, selected *ui.Signal[string], options []string) ui.Element {
	if selected == nil {
		panic("input: ComboField needs a selected option")
	}
	c := ui.Current()
	text := ui.NewSignal("")
	root := ui.Box().Style(filled)
	return root.Children(func() {
		combo := ui.ComboboxBase(text)
		in := combo.Input.Placeholder(label)
		in.Label(label).BaseStyle(s.Cursor(s.CursorText), fieldPad).
			Style(filled, s.MinWidth(0), frameLook, s.Radius(kit.Radius(1)))
		ui.Watch(func() string {
			if !slices.Contains(options, selected.Get()) {
				panic("input: ComboField needs a selected option")
			}
			return selected.Get()
		}, func(now, _ string) {
			if !in.Focused() {
				text.Set(now)
			}
		})
		in.OnFocusLeave(func() { text.Set(selected.Peek()) })
		combo.Popup(func(panel ui.Element) {
			// BaseStyle drops the width Popup gave the panel.
			panel.BaseStyle(s.Padding(4)).Style(frameLook, s.Radius(kit.Radius(1)), s.MinWidth(combo.Input.LayoutBounds().W))
			kit.Arrive(panel, kit.From{Scale: 0.96, Fade: 1}, 0)
			ui.Dynamic(func() {
				for _, option := range matchingOptions(options, combo.Filter()) {
					row := combo.Item(option).BaseStyle(across, fieldPad)
					row.Style(optionLook, s.Radius(func() float32 { return max(0, c.Theme().Radius-c.Theme().Space(0.5)) }))
					row.OnClick(func() {
						sound.Play(sound.Select)
						kit.Log("ComboField", "selected", "index", slices.Index(options, option))
						if option != selected.Peek() {
							selected.Set(option)
							root.SetChanged()
						}
					}).Children(func() { ui.Text(option) })
				}
			})
		}, ui.Placement{})
	})
}

// matchingOptions filters options, prefix matches first.
func matchingOptions(options []string, query string) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return options
	}
	var starts, contains []string
	for _, option := range options {
		lower := strings.ToLower(option)
		if strings.HasPrefix(lower, q) {
			starts = append(starts, option)
		} else if strings.Contains(lower, q) {
			contains = append(contains, option)
		}
	}
	return append(starts, contains...)
}
