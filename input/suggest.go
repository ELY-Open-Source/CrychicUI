package input

import (
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Suggest is a text input with filtering styled suggestions.
func Suggest(label string, value *ui.Signal[string], suggestions []string) ui.Element {
	if value == nil || len(suggestions) == 0 {
		panic("input: Suggest needs a value and suggestions")
	}
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		in := themed(value, label)
		in.LabelledBy(name)
		forward(root, in.Element)
		offer(root, in.Element, value, "Suggest", func() typing {
			return typing{token: value.Get(), wants: in.Focused()}
		}, func() []string { return containing(suggestions, value.Get()) }, value.Set)
	})
}

// containing returns the items holding text in any case.
func containing(items []string, text string) []string {
	var found []string
	for _, item := range items {
		if strings.Contains(strings.ToLower(item), strings.ToLower(text)) {
			found = append(found, item)
		}
	}
	return found
}

// typing is the text that matches are offered for.
type typing struct {
	token string
	// wants opens the list; ends closes it.
	wants, ends bool
}

// offer lists matches below in until picked or dismissed.
func offer(root, in ui.Element, value *ui.Signal[string], component string, now func() typing, matches func() []string, pick func(string)) {
	open := ui.NewSignal(false)
	last := ui.Untrack(now).token
	dismissed := ""
	ui.Watch(now, func(t, _ typing) {
		if t.token != last {
			last, dismissed = t.token, ""
		}
		if t.ends {
			open.Set(false)
		} else if t.wants && dismissed != t.token && len(matches()) > 0 {
			open.Set(true)
		}
	})
	ui.Watch(open.Get, func(on, was bool) {
		if was && !on {
			dismissed = now().token
		}
	})
	ui.Popover(in, open, func(panel ui.Element) {
		panel.Style(s.MinWidth(in.LayoutBounds().W))
		ui.Dynamic(func() {
			for i, item := range matches() {
				kit.OnClick(ui.Button(item).Style(filled, s.Justify(s.Start)), sound.Select, func() {
					was := value.Peek()
					pick(item)
					last = now().token
					dismissed = last
					open.Set(false)
					if value.Peek() != was {
						root.SetChanged()
					}
					kit.Log(component, "selected", "index", i)
				})
			}
		})
	})
}
