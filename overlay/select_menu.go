package overlay

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectMenuOptions tune a SelectMenu.
type SelectMenuOptions struct {
	// Placeholder shows while nothing is chosen; Empty when nothing matches.
	Placeholder, Search, Empty string
}

// SelectMenu is a button opening a searchable list of choices.
func SelectMenu(label string, options []string, chosen *ui.Signal[string], open *ui.Signal[bool], o SelectMenuOptions) ui.Element {
	name := fmt.Sprintf("overlay: SelectMenu %q", label)
	if label == "" || len(options) == 0 || chosen == nil || open == nil {
		panic(name + " needs options, a choice or -1, and open")
	}
	if slices.Contains(options, "") {
		panic(name + " options need text")
	}
	identified(name, options)
	oneOf(name+" needs options, a choice or -1, and open", options, chosen, true)
	def(&o.Placeholder, "Select")
	def(&o.Search, "Search")
	def(&o.Empty, "No matches")
	query := cleared(open)
	f := finding(query.Get, open, texts(options, ""))
	moved(open.Get, "SelectMenu")
	root := ui.Box().Style(atStart)
	return root.Children(func() {
		none := func() bool { return chosen.Get() == "" }
		trigger := kit.Press(ui.ButtonBase().BaseStyle(line, s.NoShrink(true), s.MinWidth(192), s.Gap(8), s.Padding(6, 12)).Label(label)).
			Value(chosen).HasPopup(ui.PopupDialog).
			Style(edged, hovered, s.Radius(kit.Radius(1)), s.When(open, s.Background(s.Palette.SurfaceHover)))
		trigger.OnClick(func() {
			open.Set(!open.Peek())
			root.SetChanged()
		}).Children(func() {
			ui.Text(func() string {
				if none() {
					return o.Placeholder
				}
				return chosen.Get()
			}).ContentTransition(ui.ContentTransition{}).Style(growing, single, s.When(none, s.TextColor(s.Palette.TextMuted)))
			glyph("chevrons-up-down").Style(snappy, s.TextColor(s.Palette.TextMuted), s.When(open, s.Rotate(180)))
		})
		choose := func(id string) {
			chosen.Set(id)
			open.Set(false)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("SelectMenu", "chose", "index", slices.Index(options, id))
		}
		ui.PopoverBase(trigger, bound(open, func() { root.SetChanged() }), func(panel ui.Element) {
			pop(panel, 0.95, s.Width(256), s.Padding(4), s.Gap(4))
			field := ui.TextInput(query).Placeholder(o.Search).Label(label).Style(filled).AutoFocus()
			f.keys(field, open.Peek, choose)
			f.results(label, o.Empty, choose)
		}, below(4))
	})
}
