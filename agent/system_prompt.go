package agent

import (
	"fmt"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SystemPromptOptions tune a SystemPrompt editor.
type SystemPromptOptions struct {
	Placeholder, Tokens, Hint string
}

var (
	editorLook = s.Of(filled, ringed, s.Background(s.Palette.Background), s.Overflow(s.Clip))
	editorBase = s.Of(s.Cursor(s.CursorText), s.Padding(12))
)

// SystemPrompt is an editor with a token count.
func SystemPrompt(label string, text *ui.Signal[string], o SystemPromptOptions) ui.Element {
	if label == "" || text == nil {
		panic(fmt.Sprintf("agent: SystemPrompt %q needs a label and text", label))
	}
	def(&o.Placeholder, "You are a helpful assistant.")
	def(&o.Tokens, "≈ %d tokens")
	def(&o.Hint, "Sent before every message")
	root := ui.Column().Style(editorLook, rounded()).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		ui.Row().BaseStyle(diffHead).Style(underline, s.Background(s.Palette.Surface)).Children(func() {
			tile("square-terminal", always(s.Palette.Accent), 7)
			ui.Column().Style(flexible).Children(func() {
				ui.Text(label).Style(bold, oneLine)
				note(o.Hint, 0.75).Style(oneLine)
			})
			ui.Text(func() string { return fmt.Sprintf(o.Tokens, (utf8.RuneCountInString(text.Get())+3)/4) }).BaseStyle(s.Padding(2, 8)).
				Style(countLook, rem(0.75)).ContentTransition(ui.ContentTransition{})
		})
		in := ui.TextAreaBase(text).Lines(4, 12).Placeholder(o.Placeholder)
		in.Label(label).BaseStyle(editorBase).Style(filled, mono, rem(0.85))
		in.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("SystemPrompt", "edited", "runes", utf8.RuneCountInString(text.Peek()))
		})
	})
}
