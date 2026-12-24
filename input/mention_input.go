package input

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// triggerInput inserts a chosen item after its trigger.
func triggerInput(label string, value *ui.Signal[string], items []string, trigger, component string) ui.Element {
	if value == nil || len(items) == 0 {
		panic("input: " + component + " needs a value and items")
	}
	// token is the trigger and the word being typed.
	token := func() string {
		text := value.Get()
		start := strings.LastIndex(text, trigger)
		if start < 0 || strings.ContainsAny(text[start+1:], " \n") {
			return ""
		}
		return text[start:]
	}
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		in := themed(value, label)
		in.LabelledBy(name)
		forward(root, in.Element)
		offer(root, in.Element, value, component, func() typing {
			t := token()
			return typing{token: t, wants: t != "", ends: t == ""}
		}, func() []string {
			return containing(items, strings.TrimPrefix(token(), trigger))
		}, func(item string) {
			value.Set(strings.TrimSuffix(value.Peek(), token()) + trigger + item + " ")
		})
	})
}

// MentionInput opens @ suggestions and inserts a mention.
func MentionInput(label string, value *ui.Signal[string], people []string) ui.Element {
	return triggerInput(label, value, people, "@", "MentionInput")
}
