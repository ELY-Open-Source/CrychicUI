package agent

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Suggestion is one prompt chip.
type Suggestion struct {
	ID, Text, Icon string
}

func suggestionID(p Suggestion) string { return p.ID }

// checkSuggestions panics under name on a bad prompt.
func checkSuggestions(name string, prompts []Suggestion) {
	seen := map[string]bool{}
	for _, p := range prompts {
		if p.Text == "" || p.Icon == "" || seen[p.Text] {
			panic(name + " prompts need unique text and an icon")
		}
		seen[p.Text] = true
	}
}

// Suggestions are prompt chips; a tap fills the box.
func Suggestions[V ui.ListValue[Suggestion]](label string, prompts V, draft *ui.Signal[string]) ui.Element {
	name := fmt.Sprintf("agent: Suggestions %q", label)
	read := kit.List[Suggestion](prompts)
	if label == "" || read == nil || draft == nil {
		panic(name + " needs a label, prompts and a draft")
	}
	chips := listed(read, suggestionID, name, func(all []Suggestion) {
		if len(all) == 0 {
			panic(name + " needs a label, prompts and a draft")
		}
		checkSuggestions(name, all)
	})
	root := ui.Row().BaseStyle(across, s.Wrap(true), s.Gap(8)).Style(filled).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		arrive := staggered(kit.From{Y: 8, Fade: 1}, 0, 40*time.Millisecond)
		chips.each(func(id string, item func() Suggestion) {
			b := starter(item, func() bool { return draft.Get() == item().Text })
			arrive(b).OnClick(func() {
				text := item().Text
				if draft.Peek() == text {
					return
				}
				draft.Set(text)
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("Suggestions", "filled", "index", chips.index(id))
			})
		})
	})
}
