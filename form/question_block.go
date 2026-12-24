package form

import (
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuestionBlockOptions tune a QuestionBlock.
type QuestionBlockOptions struct {
	// Hint and Placeholder are copy; Max is 280 when zero.
	Hint, Placeholder string
	Max               int
}

// QuestionBlock asks a prompt with a hint and counted answer.
func QuestionBlock(prompt string, answer *ui.Signal[string], o QuestionBlockOptions) ui.Element {
	if prompt == "" || answer == nil || o.Max < 0 {
		panic("form: QuestionBlock needs a prompt, an answer and a limit of 0 or more")
	}
	if o.Max == 0 {
		o.Max = 280
	}
	root := kit.Arrive(stack(s.Gap(4)), kit.From{Y: 8, Fade: 1}, 0)
	return root.Children(func() {
		edited(root, input.CountedField(prompt, answer, input.CountedFieldOptions{Placeholder: o.Placeholder, Max: o.Max}))
		if o.Hint != "" {
			kit.Muted(o.Hint).Style(s.FontSize(kit.Rem(0.85)))
		}
	})
}
