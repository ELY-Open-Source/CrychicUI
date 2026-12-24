package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OfflineStateOptions tune an OfflineState; empty copy reads English.
type OfflineStateOptions struct {
	Title, Text, Retry string
}

// OfflineState is a pulsing offline icon, message and Retry.
func OfflineState(onRetry func(), o OfflineStateOptions) ui.Element {
	def(&o.Title, "You are offline")
	def(&o.Text, "Check your connection, then try again.")
	def(&o.Retry, "Retry")
	needed("OfflineState", o.Title, "onRetry", onRetry)
	return state("wifi-off", s.Palette.TextMuted, o.Title, o.Text, action("OfflineState", "retry", o.Retry, true, onRetry), func(i ui.Element) {
		i.Style(ui.LiveOpacity(glow(0.45, 1, 1600*time.Millisecond, ui.Bounce(ui.EaseInOut))))
	})
}
