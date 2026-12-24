package input

import (
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// TagInputOptions tune a TagInput.
type TagInputOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// TagInput adds chips with Enter or comma.
func TagInput(tags *ui.Signal[[]string], draft *ui.Signal[string], o TagInputOptions) ui.Element {
	if tags == nil || draft == nil {
		panic("input: TagInput needs tags and draft")
	}
	def(&o.Placeholder, "Add tag")
	root := stack(8)
	add := func(text string) bool {
		tag := strings.TrimSpace(text)
		if tag == "" {
			return false
		}
		push(tags, tag)
		draft.Set("")
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("TagInput", "added", "count", len(tags.Peek()))
		return true
	}
	remove := func() {
		if len(tags.Peek()) == 0 {
			return
		}
		drop(tags, len(tags.Peek())-1)
		root.SetChanged()
		sound.Play(sound.Delete)
		kit.Log("TagInput", "removed", "count", len(tags.Peek()))
	}
	return root.Children(func() {
		ui.Show(has(tags), func() {
			wrapped().Children(func() {
				each(tags, func(i int) {
					chip := ui.Box().BaseStyle(chipBase).Style(chipLook)
					kit.Arrive(chip, kit.From{Scale: 0.7, Fade: 1}, 0).Children(func() {
						ui.Text(func() string { return item(tags, i) })
					})
				})
			})
		})
		in := themed(draft, o.Placeholder)
		in.Label(o.Placeholder)
		in.OnTextKey(func(k ui.TextKey) bool {
			switch {
			case k.Key == ui.KeyEnter:
				text := k.Text()
				k.SetText("")
				add(text)
				return true
			case k.Key == ui.KeyBackspace && k.Text() == "":
				remove()
				return true
			}
			return false
		})
		forwardIf(root, in.Element, func() bool {
			text, ended := strings.CutSuffix(draft.Peek(), ",")
			// add tells root itself.
			return !ended || !add(text)
		})
	})
}
