package choice

import (
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	searchRow  = s.Of(across, s.Gap(8), s.Padding(6, 10))
	searchLook = s.Of(s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
)

// SearchDropdownOptions tune a SearchDropdown.
type SearchDropdownOptions struct {
	// Placeholder fills the empty filter; "Search" when empty.
	Placeholder string
	// Empty shows when nothing matches; "No results" when empty.
	Empty string
}

// SearchDropdown is a select whose popup filters as you type.
func SearchDropdown[V ui.ListValue[string]](label string, list V, selected *ui.Signal[string], o SearchDropdownOptions) ui.Element {
	name := who("SearchDropdown", label)
	items := options(name, list)
	oneOf(name+" needs a label and a valid selection", label, items, same, selected)
	if o.Placeholder == "" {
		o.Placeholder = "Search"
	}
	if o.Empty == "" {
		o.Empty = "No results"
	}
	open, query := ui.NewSignal(false), ui.NewSignal("")
	root := trigger(ui.ButtonBase().Label(label).Value(selected).OnClick(func() {
		open.Set(!open.Peek())
		query.Set("")
	}), open.Get, func() { ui.Text(selected).Style(single) })
	matches := func() []string {
		var found []string
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		for _, option := range items() {
			if strings.Contains(strings.ToLower(option), q) {
				found = append(found, option)
			}
		}
		return found
	}
	pick := func(option string) {
		open.Set(false)
		sound.Play(sound.Select)
		if option != selected.Peek() {
			selected.Set(option)
			root.SetChanged()
			kit.Log("SearchDropdown", "selected", "index", place(items(), same, option))
		}
	}
	ui.PopoverBase(root, open, func(p ui.Element) {
		panel(p, root).Style(s.Gap(kit.Space(1)))
		ui.Row().BaseStyle(searchRow).Style(searchLook).Children(func() {
			ui.Icon(icon.Must("search")).Style(small, s.TextColor(s.Palette.TextMuted))
			ui.TextInputBase(query).Placeholder(o.Placeholder).OnSubmit(func() {
				if found := matches(); len(found) > 0 {
					pick(found[0])
				}
			}).Label(o.Placeholder).Style(s.Grow(1)).AutoFocus()
		})
		optionList(func(ui.Element) {
			ui.Show(func() bool { return len(matches()) == 0 }, func() {
				kit.Muted(o.Empty).BaseStyle(s.Padding(6, 10)).Style(kit.Enter)
			})
			ui.For(matches, same, func(option string) {
				entry(ui.ButtonBase().OnClick(func() { pick(option) }), option, func() bool { return selected.Get() == option }).
					Style(kit.Enter, s.Hover(hot))
			})
		})
	}, under)
	return root
}
