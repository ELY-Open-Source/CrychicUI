package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// DismissibleAlertOptions tune a DismissibleAlert.
type DismissibleAlertOptions struct {
	// Close names the close button; "Dismiss" when empty.
	Close string
}

// DismissibleAlert is a closable alert that collapses out.
func DismissibleAlert(tone Tone, title, body string, open *ui.Signal[bool], o DismissibleAlertOptions) ui.Element {
	if open == nil {
		panic("feedback: DismissibleAlert needs open state")
	}
	def(&o.Close, "Dismiss")
	root := ui.Column().Style(filled)
	return root.Children(func() {
		ui.Show(open, func() {
			box := alertBox(tone, words(title), words(body), func() {
				closer(o.Close, func() {
					open.Set(false)
					kit.Log("DismissibleAlert", "closed")
					root.SetChanged()
				})
			})
			kit.Arrive(box.Style(collapse), kit.From{Y: -6, Fade: 1}, 0)
		})
	})
}
