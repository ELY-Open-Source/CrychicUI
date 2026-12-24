package marketing

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Integration is one app tile.
type Integration struct {
	ID, Name, Text, Icon string
	Connected            bool
}

// IntegrationsOptions word the section; Connected tags linked apps.
type IntegrationsOptions struct {
	// Title follows; nil or empty shows none.
	Title           func() string
	Text, Connected string
}

// Integrations is app tiles, opened by ID; cue Tap.
func Integrations[V ui.ListValue[Integration]](apps V, opened *ui.Signal[string], o IntegrationsOptions) ui.Element {
	def(&o.Connected, "Connected")
	title := orZero(o.Title)
	label := ui.Untrack(title)
	bad := fmt.Sprintf("marketing: Integrations %q needs apps and an opened app among them", label)
	read := kit.List[Integration](apps)
	if read == nil || opened == nil {
		panic(bad)
	}
	id := func(a Integration) string { return a.ID }
	list := listed(read, id, func(all []Integration) {
		for _, a := range all {
			if blank(a.Icon) {
				panic(fmt.Sprintf("marketing: Integrations %q app %q needs an icon", label, a.Name))
			}
		}
		if at := opened.Get(); len(all) == 0 || at != "" && !slices.Contains(column(all, id), at) {
			panic(bad)
		}
		distinct("Integrations", label, all, func(a Integration) string { return a.Name }, id)
	})
	root := section(16)
	return root.Children(func() {
		heading(title, o.Text)
		ui.Box().BaseStyle(wrapping, s.Gap(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			list.each(func(id string, app func() Integration) {
				on := func() bool { return opened.Get() == id }
				b := kit.Press(ui.ButtonBase().BaseStyle(tileBase).Style(flexible, s.Basis(kit.Space(52)), s.Radius(kit.Radius(1.5)), choiceLook(on)).
					Label(func() string { return app().Name }).Checked(on))
				kit.OnClick(b, sound.Tap, func() {
					kit.Log("Integrations", "opened", "index", list.index(id))
					if opened.Peek() != id {
						opened.Set(id)
						root.SetChanged()
					}
				})
				arrive(b).Children(func() {
					ui.Box().BaseStyle(apart).Style(filled).Children(func() {
						tileOf(func() string { return app().Icon }, s.Palette.Accent, 10)
						ui.Show(func() bool { return app().Connected }, func() { kit.Chip(o.Connected, s.Palette.Success) })
					})
					say(func() string { return app().Name }, 0.9, bold, fullLine)
					ui.Show(func() bool { return app().Text != "" }, func() { mute(func() string { return app().Text }, 0.78, filled) })
				})
			})
		})
	})
}
