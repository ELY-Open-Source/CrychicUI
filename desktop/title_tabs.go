package desktop

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TitleTabsOptions word the new-tab button.
type TitleTabsOptions struct{ New string }

var (
	tabsBase  = s.Of(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(4), s.Padding(6, 8, 0, 8))
	stripBase = s.Of(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(4))
	tabBase   = s.Of(middle, s.MaxWidth(192), s.Padding(8, 12))
	tabLook   = s.Of(rest, s.Basis(0), eased, muted, hovers(s.Palette.Border, 0.4),
		s.Checked(s.Background(s.Palette.Background), s.TextColor(s.Palette.Text)))
	addBase = s.Of(middle, s.Padding(6), s.Margin(0, 0, 4, 0))
)

// TitleTabs are tabs in a title bar; cue Select.
func TitleTabs[V ui.ListValue[string]](tabs V, picked *ui.Signal[string], onNew func(), o TitleTabsOptions) ui.Element {
	def(&o.New, "New tab")
	bad := func(n int) string {
		return fmt.Sprintf("desktop: TitleTabs needs tabs and a picked one, got %d tabs", n)
	}
	read := listed("TitleTabs", "tabs", tabs, func(all []string) { unique("TitleTabs", all) })
	if picked == nil {
		panic(bad(len(ui.Untrack(read))))
	}
	needs("TitleTabs", "onNew", onNew)
	ui.Effect(func() {
		if all := read(); !slices.Contains(all, picked.Get()) {
			panic(bad(len(all)))
		}
	})
	root := ui.Box().BaseStyle(tabsBase).Style(filled, bar, under).Role(ui.RoleTabList)
	kit.Arrive(root, kit.From{Y: -4, Fade: 1}, 0)
	return root.Children(func() {
		lights(always(true))
		ui.Box().BaseStyle(stripBase).Style(rest).Children(func() {
			ui.For(read, same, func(name string) {
				b := ui.ButtonBase().BaseStyle(tabBase).Label(name).Role(ui.RoleTab).
					Checked(func() bool { return picked.Get() == name }).Style(tabLook, topRounded())
				b.OnClick(func() {
					if picked.Peek() == name {
						return
					}
					picked.Set(name)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("TitleTabs", "picked", "index", slices.Index(ui.Untrack(read), name))
				}).Children(func() { ui.Text(name).Style(rem(0.78), fullLine, center) })
			})
		})
		add := kit.Press(ui.ButtonBase().BaseStyle(addBase).Label(o.New).Style(kept, pill, triggerLook))
		kit.OnClick(add, sound.Tap, func() {
			kit.Log("TitleTabs", "new tab")
			onNew()
		}).Children(func() { glyph("plus", 14).Style(muted) })
	})
}

// topRounded rounds the upper corners by the theme's radius.
func topRounded() s.Attr {
	r := kit.Radius(1)
	return s.Dynamic(func() s.Attr { return s.Radius(r(), r(), 0, 0) })
}
