package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var menuBase = s.Of(line, s.Gap(6), s.Padding(6, 10))

// LanguageMenu lists languages with a check on the chosen one.
func LanguageMenu(label string, langs []string, chosen *ui.Signal[string], open *ui.Signal[bool]) ui.Element {
	bad := fmt.Sprintf("navigation: LanguageMenu %q needs languages, a choice and open", label)
	if label == "" || len(langs) == 0 || chosen == nil || open == nil {
		panic(bad)
	}
	kit.Unique(langs, same, who("LanguageMenu", label))
	oneOf(bad, langs, chosen)
	m := dropdown("LanguageMenu", open)
	opening(m.Trigger.BaseStyle(menuBase), label, open.Get).Children(func() {
		glyph("globe")
		ui.Text(chosen).Style(single).ContentTransition(ui.ContentTransition{})
	})
	popup(m, 48, func() {
		for i, lang := range langs {
			checked(m, lang, func() bool { return chosen.Get() == lang }, sound.Select, nil, func() {
				chosen.Set(lang)
				kit.Log("LanguageMenu", "chose", "index", i)
			})
		}
	})
	return m.Trigger
}
