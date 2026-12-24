package overlay

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// MentionMenuOptions tune a MentionMenu.
type MentionMenuOptions struct {
	// Empty shows when no one matches.
	Empty string
}

// MentionMenu pops people matching query under the caller's field.
func MentionMenu[Q ui.StringValue](label string, field ui.Element, query Q, people []string, chosen *ui.Signal[string], open *ui.Signal[bool], o MentionMenuOptions) ui.Element {
	name := fmt.Sprintf("overlay: MentionMenu %q", label)
	if label == "" || len(people) == 0 || chosen == nil || open == nil {
		panic(name + " needs people, a choice or -1, and open")
	}
	if slices.Contains(people, "") {
		panic(name + " people need names")
	}
	nonNil("MentionMenu", "field", field)
	nonNil("MentionMenu", "query", query)
	identified(name, people)
	oneOf(name+" needs people, a choice or -1, and open", people, chosen, true)
	def(&o.Empty, "No one found")
	moved(open.Get, "MentionMenu")
	root := ui.Box()
	return root.Children(func() {
		f := finding(str(query), open, texts(people, "user"))
		f.suggest(field, label, o.Empty, open, func() { root.SetChanged() }, func(id string) {
			chosen.Set(id)
			open.Set(false)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("MentionMenu", "chose", "index", slices.Index(people, id))
		})
	})
}
