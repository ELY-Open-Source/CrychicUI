package input

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// inlineEdit is the shared click-to-edit behavior.
func inlineEdit(value *ui.Signal[string], size float32, weight s.Attr, placeholder string) ui.Element {
	if value == nil {
		panic("input: inline edit needs a value")
	}
	editing, draft := ui.NewSignal(false), ui.NewSignal("")
	root := ui.Box().Style(filled)
	return root.Children(func() {
		ui.Show(editing, func() {
			in := themed(draft, placeholder)
			in.AutoFocus().Label("Edit text").BaseStyle(s.Cursor(s.CursorText), s.Padding(4, 0)).Style(s.Background(s.Palette.Surface))
			in.OnTextKey(func(k ui.TextKey) bool {
				switch k.Key {
				case ui.KeyEnter:
					text := k.Text()
					editing.Set(false)
					if text != value.Peek() {
						value.Set(text)
						root.SetChanged()
					}
					sound.Play(sound.Success)
					kit.Log("InlineEdit", "saved", "count", len([]rune(text)))
					return true
				case ui.KeyEscape:
					editing.Set(false)
					return true
				}
				return false
			})
		}, func() {
			b := ui.ButtonBase().Label("Edit text").BaseStyle(across, s.Padding(4, 0)).Style(filled, s.TextColor(s.Palette.Text))
			kit.Press(b).OnClick(func() {
				draft.Set(value.Peek())
				editing.Set(true)
			}).Children(func() {
				ui.Text(func() string {
					if value.Get() == "" {
						return placeholder
					}
					return value.Get()
				}).Style(s.FontSize(kit.Rem(size)), weight)
			})
		})
	})
}

// InlineEditOptions tune an InlineEdit.
type InlineEditOptions struct {
	// Placeholder shows while the value is empty.
	Placeholder string
}

// InlineEdit turns text into an input and saves with Enter.
func InlineEdit(value *ui.Signal[string], o InlineEditOptions) ui.Element {
	def(&o.Placeholder, "Empty text")
	return inlineEdit(value, 1, s.Of(), o.Placeholder)
}
