package content

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// MarkdownOptions title the view.
type MarkdownOptions struct {
	// Title follows; an empty one hides the bar.
	Title func() string
}

// Markdown is a styled view of Markdown text.
func Markdown[V ui.StringValue](src V, o MarkdownOptions) ui.Element {
	read, title := str(src), str(o.Title)
	text := ui.NewMemo(func() string {
		v := read()
		if blank(v) {
			panic(fmt.Sprintf("content: Markdown %q needs text", ui.Untrack(title)))
		}
		return v
	})
	return card().Style(clipped).Role(ui.RoleGroup).Children(func() {
		ui.Show(func() bool { return title() != "" }, func() {
			ui.Box().BaseStyle(across, s.Gap(8), s.Padding(10, 16)).Style(barLook).Children(func() {
				glyph("file-text", 16).Style(muted)
				say(title, 0.78, mono, bold, restLine)
			})
		})
		ui.Column().BaseStyle(s.Padding(20)).Style(filled).Children(func() { markdown.View(text, nil).Style(filled) })
	})
}
