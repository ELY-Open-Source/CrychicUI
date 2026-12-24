package form

import (
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// ConsentOptions tune a Consent.
type ConsentOptions struct {
	// Submit labels the button the check enables.
	Submit string
}

// Consent is a terms check that enables its submit button.
func Consent(terms string, agreed *ui.Signal[bool], onSubmit func(), o ConsentOptions) ui.Element {
	if terms == "" || agreed == nil {
		panic("form: Consent needs terms and a value")
	}
	needs("Consent", "onSubmit", onSubmit)
	def(&o.Submit, "Continue")
	root := stack(formBase)
	return root.Children(func() {
		check := edited(root, choice.Check(terms, agreed))
		submits(o.Submit, sound.Tap, check, agreed.Get, func() {
			kit.Log("Consent", "submit")
			onSubmit()
		})
	})
}
