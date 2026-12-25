package choice

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	countLook = s.Of(round, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
	multiLook = s.Of(quickly, s.Hover(s.Background(s.Palette.Surface)))
)

// MultiDropdown is a select of checks with a count.
func MultiDropdown[V ui.ListValue[string]](label string, list V, selected *ui.Signal[[]string]) ui.Element {
	name := who("MultiDropdown", label)
	items := options(name, list)
	subset(name, items, selected)
	if label == "" {
		panic("choice: " + name + " needs a label")
	}
	open := ui.NewSignal(false)
	root := trigger(ui.ButtonBase().Label(label).OnClick(func() { open.Set(!open.Peek()) }), open.Get, func() {
		ui.Row().BaseStyle(across, s.Gap(8)).Children(func() {
			ui.Text(label).Style(single)
			kit.Numeric(func() string { return strconv.Itoa(len(selected.Get())) }).BaseStyle(s.Padding(0, 6)).
				Style(countLook, s.FontSize(kit.Rem(0.85)), pops(func() bool { return len(selected.Get()) > 0 }))
		})
	})
	ui.PopoverBase(root, open, func(p ui.Element) {
		panel(p, root)
		top := ui.Untrack(items)
		optionList(func(ui.Element) {
			ui.For(items, same, func(option string) {
				on := holds(selected, option)
				row := toggled(ui.RoleCheckBox, on, func() {
					selected.Set(flip(selected.Peek(), option))
					root.SetChanged()
					kit.Log("MultiDropdown", "toggled", "count", len(selected.Peek()))
				}).Label(option).Group().BaseStyle(entryBase).Style(multiLook, s.Radius(kit.Radius(1)))
				if option == top[0] {
					row.AutoFocus()
				}
				row.Children(func() {
					box(on, nil)
					ui.Text(option).Style(single)
				})
			})
		})
	}, under)
	return root
}
