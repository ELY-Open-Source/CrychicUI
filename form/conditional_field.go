package form

import (
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// springing opens and closes content with a bounce.
var springing = s.Of(s.Overflow(s.Clip),
	ui.Animate(&ui.Transition{Animation: ui.Bouncy, Colors: true, Opacity: true, Shadow: true, Position: true, Size: true}),
	s.Enter(s.Collapse(true), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)))

// ConditionalField shows content under a switch; its height springs.
func ConditionalField(label string, on *ui.Signal[bool], content func()) ui.Element {
	if label == "" || on == nil || content == nil {
		panic("form: ConditionalField needs a label, a switch and content")
	}
	root := stack(s.Gap(12))
	return root.Children(func() {
		edited(root, choice.Toggle(label, on)).
			OnChange(func() { kit.Log("ConditionalField", "toggled", "on", on.Peek()) })
		ui.Show(on, func() { stack(s.Gap(12)).Style(springing).Children(content) })
	})
}
