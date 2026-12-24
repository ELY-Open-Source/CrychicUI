package input

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
)

// RichEditor is a rich text editor with a styled toolbar.
func RichEditor(doc *richtext.Document) ui.Element {
	if doc == nil {
		panic("input: RichEditor needs a document")
	}
	root := stack(8)
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(4)).Children(func() {
			for _, action := range []struct {
				label, icon string
				state       func(f richtext.Formatting) richtext.FormatState
				run         func()
			}{
				{"Bold", "bold", func(f richtext.Formatting) richtext.FormatState { return f.Bold }, doc.ToggleBold},
				{"Italic", "italic", func(f richtext.Formatting) richtext.FormatState { return f.Italic }, doc.ToggleItalic},
				{"Underline", "underline", func(f richtext.Formatting) richtext.FormatState { return f.Underline }, doc.ToggleUnderline},
			} {
				b := ui.ButtonBase().Label(action.label).BaseStyle(buttonBase, s.Padding(4)).
					Checked(func() bool { return action.state(doc.Formatting()) == richtext.FormatOn }).
					Style(s.Radius(kit.Radius(1)), s.Checked(s.Background(s.Palette.Accent.Alpha(0.14))))
				kit.OnClick(kit.Press(b), sound.Toggle, func() {
					action.run()
					root.SetChanged()
					kit.Log("RichEditor", "toggled", "action", action.label)
				}).Children(func() { glyph(icon.Must(action.icon)) })
			}
		})
		richtext.Editor(doc, richtext.EditorOptions{OnChange: func() {
			sound.Play(sound.Tick)
			root.SetChanged()
		}}).Label("Rich text editor").Style(filled, s.Grow(1), s.MinHeight(kit.Rem(12)))
	})
}
