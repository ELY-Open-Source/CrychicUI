package agent

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/layout"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToolCallOptions word the states and the input heading.
type ToolCallOptions struct {
	Pending, Running, Done, Failed, Input string
}

var (
	foldLook = s.Of(panel, s.Overflow(s.Clip))
	foldBase = s.Of(across, s.NoShrink(true), s.Gap(8), s.Padding(8, 12))
	foldHead = s.Of(hovering, snappy)
	argsBase = s.Of(s.Gap(6), s.Padding(8, 12, 12))
)

// ToolCall shows a tool name, arguments and status; it expands.
func ToolCall[A ui.StringValue](name string, args A, state func() StepState, open *ui.Signal[bool], o ToolCallOptions) ui.Element {
	needs := func(v StepState) string {
		return fmt.Sprintf("agent: ToolCall %q needs a name, open and a known state, got %d", name, v)
	}
	need(fmt.Sprintf("ToolCall %q", name), "state", state)
	need(fmt.Sprintf("ToolCall %q", name), "args", args)
	now := valid(state, func(v StepState) bool { return name != "" && open != nil && v <= StepFailed }, needs)
	def(&o.Pending, "Pending")
	def(&o.Running, "Running")
	def(&o.Done, "Done")
	def(&o.Failed, "Failed")
	def(&o.Input, "Input")
	given := str(args)
	root := ui.Column().Style(foldLook, rounded())
	return root.Children(func() {
		head := ui.ButtonBase().BaseStyle(foldBase).Style(filled, foldHead).Label(name).Expanded(open)
		unfolds(root, head, open, "ToolCall").Children(func() {
			mark(now.Get)
			glyph("wrench").Style(muted)
			ui.Text(name).Style(bold, mono, rem(0.85), kept, oneLine)
			note(given, 0.8).Style(mono, restLine)
			stateBadge(now.Get, o.Pending, o.Running, o.Done, o.Failed)
			glyph("chevron-down").Style(muted, snappy, s.When(open, s.Rotate(180)))
		})
		layout.Collapse(open, func() {
			ui.Column().BaseStyle(argsBase).Style(filled).Children(func() {
				note(o.Input, 0.7).Style(bold)
				ui.Text(func() string {
					if text := given(); text != "" {
						return text
					}
					return "{}"
				}).BaseStyle(s.Padding(8)).Style(filled, mono, rem(0.8), rounded(), s.Background(s.Palette.Surface))
			})
		})
	})
}
