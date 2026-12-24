package desktop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PrefTab is a preferences pane; its ID lasts.
type PrefTab struct{ ID, Name, Icon string }

func prefID(t PrefTab) string { return t.ID }

var (
	prefsBase = s.Of(across, s.Gap(4), s.Padding(0, 12, 8, 12))
	prefBase  = s.Of(middle, s.Padding(6, 10))
	prefLook  = s.Of(kept, muted, hovers(s.Palette.Border, 0.5), s.Checked(s.Background(s.Palette.Border), s.TextColor(s.Palette.Accent)))
)

// Preferences is a window of icon tabs; cue Select.
func Preferences[V ui.ListValue[PrefTab]](tabs V, picked *ui.Signal[string], body func(tab string)) ui.Element {
	bad := func(n int) string {
		return fmt.Sprintf("desktop: Preferences needs tabs, a picked one and a body, got %d tabs", n)
	}
	read := listed("Preferences", "tabs", tabs, func(all []PrefTab) {
		for _, tb := range all {
			if tb.Icon == "" {
				panic(fmt.Sprintf("desktop: Preferences tab %q needs an icon", tb.Name))
			}
		}
		unique("Preferences", column(all, func(tb PrefTab) string { return tb.Name }))
		unique("Preferences", column(all, prefID))
	})
	if picked == nil || body == nil {
		panic(bad(len(ui.Untrack(read))))
	}
	ui.Effect(func() {
		if all := read(); place(all, prefID, picked.Get()) < 0 {
			panic(bad(len(all)))
		}
	})
	root := window().Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Column().Style(filled, bar, under).Children(func() {
			titleBar(func() string {
				tab, _ := find(read(), prefID, picked.Get())
				return tab.Name
			}, always(true))
			ui.ScrollView().Style(filled, s.Direction(s.Horizontal), s.Overflow(s.ScrollX)).Role(ui.RoleTabList).Children(func() {
				ui.Row().BaseStyle(prefsBase).Children(func() {
					each(read, prefID, func(id string, tab func() PrefTab) {
						prefTab(tab, func() bool { return picked.Get() == id }).OnClick(func() {
							if picked.Peek() == id {
								return
							}
							picked.Set(id)
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("Preferences", "pane", "index", place(ui.Untrack(read), prefID, id))
						})
					})
				})
			})
		})
		ui.DynamicOn(picked.Get, func(id string) {
			pane := ui.Column().BaseStyle(s.Padding(20)).Style(filled)
			kit.Arrive(pane, kit.From{Y: 4, Fade: 1}, 0).Children(func() { body(id) })
		})
	})
}

func prefTab(tab func() PrefTab, on func() bool) ui.Element {
	name := func() string { return tab().Name }
	b := kit.Press(ui.ButtonBase().BaseStyle(prefBase).Label(name).Role(ui.RoleTab).Checked(on).Style(prefLook, rounded(1)))
	return b.Children(func() {
		ui.Column().BaseStyle(centered, s.Gap(4)).Children(func() {
			glyph(func() string { return tab().Icon }, 20)
			ui.Text(name).BaseStyle(s.MaxWidth(96)).
				Style(rem(0.7), hugging, s.TextColor(s.Palette.Text), s.When(on, s.TextColor(s.Palette.Accent)))
		})
	})
}
