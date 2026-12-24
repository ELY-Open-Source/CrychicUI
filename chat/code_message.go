package chat

import (
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CodeMessageOptions name the copy button and hear it.
type CodeMessageOptions struct {
	Copy string
	// OnCopy runs once the code is on the clipboard.
	OnCopy func()
}

var codeBase = s.Of(s.MaxWidth(400), s.Gap(4), s.Padding(8, 12))

// CodeMessage is a code block bubble with copy.
func CodeMessage(lang, code string, o CodeMessageOptions) ui.Element {
	if code == "" {
		panic("chat: CodeMessage needs code")
	}
	def(&o.Copy, "Copy")
	root := surfaced(codeBase, theirLook).Role(ui.RoleGroup).Label(lang)
	return kit.Arrive(root, rising, 0).Children(func() {
		ui.Box().BaseStyle(across).Style(filled).Children(func() {
			note(lang, 0.75).Style(bold, restLine)
			button.CopyButton(o.Copy, code, button.CopyButtonOptions{OnCopy: func() {
				kit.Log("CodeMessage", "copied", "runes", utf8.RuneCountInString(code))
				if o.OnCopy != nil {
					o.OnCopy()
				}
			}})
		})
		ui.Text(code).Style(s.Font("monospace"), rem(0.85))
	})
}
