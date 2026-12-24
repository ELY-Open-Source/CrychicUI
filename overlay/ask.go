package overlay

import (
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// asking is how a one-line dialog reads and sends.
type asking struct {
	component, title, label, cancel, submit string
	// rename selects the name's stem and needs a change.
	rename   bool
	onAction func(id string)
	onClose  func()
}

// ask is a one-line dialog submitting a draft.
func ask(a asking, value *ui.Signal[string], open *ui.Signal[bool]) {
	moved(open.Get, a.component)
	dialog(open, a.onClose, a.title, 400, func() {
		draft := ui.NewSignal(value.Peek())
		ok := func() bool {
			return strings.TrimSpace(draft.Get()) != "" && (!a.rename || draft.Get() != value.Get())
		}
		submit := func() {
			if !ok() {
				return
			}
			value.Set(draft.Peek())
			open.Set(false)
			sound.Play(sound.Success)
			kit.Log(a.component, "submitted", "length", len(value.Peek()))
			tell(a.onAction, "submit")
		}
		ui.Text(a.title).Style(bold, s.FontSize(kit.Rem(1.1)))
		field := ui.TextInput(draft).OnSubmit(submit)
		ignoreHeld(field.Label(a.label).Style(filled).AutoFocus())
		if a.rename {
			name := draft.Peek()
			if dot := strings.LastIndex(name, "."); dot > 0 {
				name = name[:dot]
			}
			field.SetTextSelection(0, utf8.RuneCountInString(name))
		}
		ui.Box().BaseStyle(atEnd).Style(filled).Children(func() {
			button.Ghost(a.cancel, closer(open, a.onClose))
			primary(a.submit, accent, submit).Disabled(func() bool { return !ok() })
		})
	})
}
