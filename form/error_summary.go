package form

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// ErrorSummaryOptions tune an ErrorSummary.
type ErrorSummaryOptions struct {
	// Title formats the error count in.
	Title string
}

// ErrorSummary counts the form's errors; each focuses its field.
func ErrorSummary[V ui.ListValue[feedback.FormError]](errors V, o ErrorSummaryOptions) ui.Element {
	needs("ErrorSummary", "errors", errors)
	def(&o.Title, "Fix %d problems")
	read := kit.List[feedback.FormError](errors)
	count := ui.NewMemo(func() int { return len(read()) })
	ui.Watch(count.Get, func(now, before int) {
		if now > before {
			sound.Play(sound.Error)
			kit.Log("ErrorSummary", "errors", "count", now)
		}
	})
	// The list on its way out keeps the last errors.
	var last []feedback.FormError
	shown := ui.NewMemoFunc(func() []feedback.FormError {
		if now := read(); len(now) > 0 {
			last = now
		}
		return last
	}, nil)
	return ui.Column().Style(filled).Children(func() {
		ui.Show(func() bool { return count.Get() > 0 }, func() {
			ui.Box().Style(filled, swapped).Children(func() {
				feedback.ErrorList(shown, feedback.ErrorListOptions{
					Title: func() string { return fmt.Sprintf(o.Title, len(shown.Get())) }})
			})
		})
	})
}
