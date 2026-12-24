package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MaintenanceOptions tune a Maintenance; empty copy reads English.
type MaintenanceOptions struct {
	Title, Text string
}

// Maintenance is a rocking tools icon and a message.
func Maintenance(o MaintenanceOptions) ui.Element {
	def(&o.Title, "Down for maintenance")
	def(&o.Text, "We will be back shortly.")
	return state("wrench", s.Palette.Warning, o.Title, o.Text, nil, func(i ui.Element) {
		i.Style(ui.LivePose(ui.AnimatedPose{Rotate: pulse(-14, 14, 1400*time.Millisecond, ui.Bounce(ui.EaseInOut))}))
	})
}
