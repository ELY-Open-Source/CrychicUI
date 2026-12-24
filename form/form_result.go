package form

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/egoist/mygo/ui"
)

// Outcome is where a submitted form stands.
type Outcome int

// Outcomes of a submission.
const (
	Pending Outcome = iota
	Succeeded
	Failed
)

// FormResultOptions tune a FormResult.
type FormResultOptions struct {
	// Copy for the success and error panels.
	SuccessTitle, SuccessText, Done, ErrorTitle, ErrorText, Retry string
}

// FormResult swaps the form for a success or error panel.
func FormResult(outcome func() Outcome, onAction func(), o FormResultOptions, content func()) ui.Element {
	needs("FormResult", "outcome", outcome)
	needs("FormResult", "onAction", onAction)
	now := ui.NewMemo(func() Outcome {
		v := outcome()
		if content == nil || v < Pending || v > Failed {
			panic(fmt.Sprintf("form: FormResult needs content and a known outcome, not %d", v))
		}
		return v
	})
	now.Peek()
	def(&o.SuccessTitle, "Sent")
	def(&o.SuccessText, "We got it. Thank you.")
	def(&o.Done, "Done")
	def(&o.ErrorText, "We could not send it. Try again.")
	return ui.Box().Style(filled).Children(func() {
		ui.DynamicOn(now.Get, func(v Outcome) {
			ui.Column().Style(filled, swapped).Children(func() {
				switch v {
				case Succeeded:
					feedback.SuccessState(o.SuccessTitle, o.SuccessText, o.Done, onAction)
				case Failed:
					feedback.ErrorState(o.ErrorText, onAction, feedback.ErrorStateOptions{Title: o.ErrorTitle, Retry: o.Retry})
				default:
					content()
				}
			})
		})
	})
}
