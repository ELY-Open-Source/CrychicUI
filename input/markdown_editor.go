package input

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// MarkdownEditorOptions tune a MarkdownEditor.
type MarkdownEditorOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

var crossfade = s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}}),
	s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))

// MarkdownEditor edits Markdown beside a cross-fading preview.
func MarkdownEditor(source *ui.Signal[string], o MarkdownEditorOptions) ui.Element {
	if source == nil {
		panic("input: MarkdownEditor needs a source")
	}
	def(&o.Placeholder, "Write Markdown")
	half := s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0))
	root := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(12)).Style(filled)
	return root.Children(func() {
		in := area(source, o.Placeholder)
		in.Label(o.Placeholder).Style(half, s.MinHeight(kit.Rem(10)))
		forward(root, in.Element)
		ui.Box().BaseStyle(s.Padding(12)).Style(half, s.MinHeight(kit.Rem(10)), s.Radius(kit.Radius(1)), s.Background(s.Palette.Surface)).
			Children(func() {
				ui.DynamicOn(source.Get, func(text string) {
					ui.Box().Style(filled, crossfade).Children(func() { markdown.View(text, nil) })
				})
			})
	})
}
