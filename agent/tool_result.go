package agent

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToolResultOptions word the line count and copy.
type ToolResultOptions struct {
	Lines, Copy string
	// OnCopy runs once the body is on the clipboard.
	OnCopy func()
}

var bodyBase = s.Of(s.Overflow(s.Scroll), s.MaxHeight(192), s.Padding(8, 12))

// ToolResult is a collapsible result body with copy.
func ToolResult[B ui.StringValue](name string, body B, open *ui.Signal[bool], o ToolResultOptions) ui.Element {
	bad := fmt.Sprintf("agent: ToolResult %q needs a name, a body and open", name)
	if name == "" || kit.IsNil(body) || open == nil {
		panic(bad)
	}
	text := filledText(str(body), bad)
	def(&o.Lines, "%d lines")
	def(&o.Copy, "Copy")
	lines := func() int { return strings.Count(strings.TrimRight(text.Get(), "\n"), "\n") + 1 }
	root := ui.Column().Style(foldLook, rounded())
	return root.Children(func() {
		ui.Row().BaseStyle(across, s.PaddingEnd(8)).Style(filled).Children(func() {
			head := ui.ButtonBase().BaseStyle(foldBase).Style(flexible, foldHead).Label(name).Expanded(open)
			unfolds(root, head, open, "ToolResult").Children(func() {
				chevron(open, -90).Style(muted)
				glyph("file-output").Style(s.TextColor(s.Palette.Success))
				ui.Text(name).Style(bold, rem(0.9), restLine)
				tag(func() string { return fmt.Sprintf(o.Lines, lines()) })
			})
			button.CopyButton(o.Copy, text, button.CopyButtonOptions{OnCopy: func() {
				kit.Log("ToolResult", "copied", "lines", lines())
				if o.OnCopy != nil {
					o.OnCopy()
				}
			}})
		})
		layout.Collapse(open, func() {
			// The keyboard scrolls it, as nothing inside takes the focus.
			view := ui.ScrollView().BaseStyle(bodyBase).Style(filled, rounded(), s.Background(s.Palette.Surface)).
				Focusable().FocusRingOffset(-2).Label(name)
			view.Children(func() { ui.Text(text).Style(mono, rem(0.8)) })
		})
	})
}
