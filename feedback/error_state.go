package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ErrorStateOptions tune an ErrorState.
type ErrorStateOptions struct {
	// Title heads it; "Something went wrong" when empty.
	Title string
	// Retry labels the button; "Retry" when empty.
	Retry string
}

// ErrorState is a shaking error icon, message and Retry.
func ErrorState(message string, onRetry func(), o ErrorStateOptions) ui.Element {
	def(&o.Title, "Something went wrong")
	def(&o.Retry, "Retry")
	needed("ErrorState", o.Title, "onRetry", onRetry)
	root := state("circle-alert", s.Palette.Danger, o.Title, message, action("ErrorState", "retry", o.Retry, false, onRetry), func(i ui.Element) {
		i.Style(ui.LivePose(ui.AnimatedPose{X: ui.Keyframes(shake)}))
	})
	sound.Play(sound.Error)
	kit.Log("ErrorState", "shown")
	return root
}
