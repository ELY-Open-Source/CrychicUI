package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	listboxLook = s.Of(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	listboxRow  = s.Of(line, s.Padding(6, 10))
	listboxItem = s.Of(quickly, s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.TextColor(s.Palette.Accent), s.Background(s.Transparent)))
	highlight = s.Of(cover, s.Background(s.Palette.Accent.Alpha(0.12)))
)

// Listbox is an inline list choosing one; its highlight slides.
func Listbox[V ui.ListValue[string]](label string, list V, selected *ui.Signal[string]) ui.Element {
	name := who("Listbox", label)
	items := options(name, list)
	oneOf(name+" needs a label and a valid selection", label, items, same, selected)
	root := ui.Box().BaseStyle(s.Padding(4)).Style(listboxLook, s.Radius(corner(0, 2)))
	slide := slides()
	return root.Children(func() {
		picker(func() {
			root.SetChanged()
			kit.Log("Listbox", "selected", "index", place(items(), same, selected.Peek()))
		}, func(heard func(ui.Element) ui.Element) {
			ui.For(items, same, func(option string) {
				r := kit.Radius(1)
				heard(ui.RadioBase(selected, option)).Label(option).BaseStyle(listboxRow).Style(listboxItem, s.Radius(r)).Children(func() {
					ui.Show(func() bool { return selected.Get() == option }, func() {
						ui.Box().Style(highlight, s.Radius(r), slide)
					})
					ui.Text(option).Style(single)
				})
			})
		}).Label(label).BaseStyle(stacked, s.Gap(2))
	})
}
