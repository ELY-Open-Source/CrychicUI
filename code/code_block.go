package code

import (
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// CodeBlockOptions name the file and the copy button.
type CodeBlockOptions struct {
	// Title is a file name shown before the language.
	Title string
	Copy  string
	// OnCopy runs once the code is on the clipboard.
	OnCopy func()
}

// CodeBlock is numbered, highlighted code with a language and copy.
func CodeBlock(lang, code string, o CodeBlockOptions) ui.Element {
	if lang == "" || code == "" {
		panic("code: CodeBlock needs a language and code")
	}
	def(&o.Copy, "Copy")
	def(&o.Title, lang)
	root := ui.Column().Style(surface, rounded()).Role(ui.RoleGroup).Label(o.Title)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		codeHeader(o.Title, lang, func() {
			button.CopyButton(o.Copy, code, copied(o.OnCopy, func() {
				root.SetChanged()
				kit.Log("CodeBlock", "copied", "runes", utf8.RuneCountInString(code))
			}))
		})
		codeBody(lang, code, true, nil, nil)
	})
}

// copied runs log, then the caller's own func if set.
func copied(onCopy, log func()) button.CopyButtonOptions {
	return button.CopyButtonOptions{OnCopy: func() {
		log()
		if onCopy != nil {
			onCopy()
		}
	}}
}
