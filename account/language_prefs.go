package account

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LanguagePrefsOptions word the card; Note takes the region.
type LanguagePrefsOptions struct{ Title, Language, Region, Note string }

// LanguagePrefs picks language and region; cue Open, Select.
func LanguagePrefs[L, R ui.ListValue[string]](languages L, lang *ui.Signal[string], regions R, region *ui.Signal[string], o LanguagePrefsOptions) ui.Element {
	bad := fmt.Sprintf("account: LanguagePrefs %q needs choices holding the current language and region", o.Title)
	langs, places := kit.List[string](languages), kit.List[string](regions)
	if langs == nil || places == nil || lang == nil || region == nil {
		panic(bad)
	}
	ui.Effect(func() {
		if !slices.Contains(langs(), lang.Get()) || !slices.Contains(places(), region.Get()) {
			panic(bad)
		}
		unique("LanguagePrefs", langs())
		unique("LanguagePrefs", places())
	})
	def(&o.Title, "Language and region")
	def(&o.Language, "Language")
	def(&o.Region, "Region")
	def(&o.Note, "Dates, numbers and currency follow %s.")
	root := card(formBase).Role(ui.RoleGroup)
	return root.Children(func() {
		head("languages", o.Title, "")
		picker(root, o.Language, "languages", langs, lang)
		picker(root, o.Region, "globe", places, region)
		ui.Column().Style(filled).Children(func() {
			ui.DynamicOn(region.Get, func(at string) {
				kit.Arrive(kit.Muted(fmt.Sprintf(o.Note, at)).Style(size(0.78), filled), kit.From{Fade: 1}, 0)
			})
		})
	})
}

// picker is a captioned trigger opening a choice list.
func picker(root ui.Element, caption, mark string, choices func() []string, value *ui.Signal[string]) {
	captioned(caption, func(ui.Element) {
		m, open := menu("LanguagePrefs")
		kit.Press(m.Trigger.BaseStyle(row, s.Gap(8), s.Padding(8, 12)).Label(caption).Value(value).
			Style(filled, rounded(1), openLook, s.When(open, s.BorderColor(s.Palette.Accent)))).Children(func() {
			glyph(mark, 16).Style(muted)
			ui.Text(value).Style(size(0.88), s.Grow(1), single).ContentTransition(ui.ContentTransition{})
			chevron(16, open)
		})
		m.Popup(func(panel ui.Element) {
			menuPanel(panel, s.MinWidth(240), 0.5)
			menuRows(256, func() {
				ui.For(choices, same, func(choice string) {
					choiceItem(m, always(choice), func() bool { return value.Get() == choice }, func() {}, func() {
						if value.Peek() == choice {
							return
						}
						value.Set(choice)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("LanguagePrefs", "selected", "index", slices.Index(ui.Untrack(choices), choice))
					})
				})
			})
		})
	})
}
