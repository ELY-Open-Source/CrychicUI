package input

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FilterSearchOptions tune a FilterSearch.
type FilterSearchOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// FilterSearch has a search field with toggleable filter chips.
func FilterSearch(query *ui.Signal[string], filters []string, selected *ui.Signal[[]string], o FilterSearchOptions) ui.Element {
	if query == nil || selected == nil || len(filters) == 0 {
		panic("input: FilterSearch needs query, filters and selection")
	}
	def(&o.Placeholder, "Search")
	root := stack(8)
	return root.Children(func() {
		in := themed(query, o.Placeholder)
		in.Label(o.Placeholder)
		forward(root, in.Element)
		wrapped().Children(func() {
			for _, filter := range filters {
				on := func() bool { return slices.Contains(selected.Get(), filter) }
				chip := ui.ButtonBase().Label(filter).Checked(on).BaseStyle(chipBase, s.NoShrink(true)).
					Style(s.Radius(999), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), chipMoves,
						s.Checked(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent)))
				kit.OnClick(chip, sound.Toggle, func() {
					if slices.Contains(selected.Peek(), filter) {
						selected.Set(slices.DeleteFunc(slices.Clone(selected.Peek()), func(s string) bool { return s == filter }))
					} else {
						push(selected, filter)
					}
					root.SetChanged()
					kit.Log("FilterSearch", "toggled", "count", len(selected.Peek()))
				}).Children(func() {
					ui.Show(on, func() { glyph(icon.Must("check")) })
					ui.Text(filter)
				})
			}
		})
	})
}

var chipMoves = ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Position: true, Size: true})
