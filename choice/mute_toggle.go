package choice

import (
	"github.com/egoist/mygo/ui"
)

// MuteToggle is a speaker that mutes and unmutes.
func MuteToggle(label string, muted *ui.Signal[bool]) ui.Element {
	return iconToggle("MuteToggle", label, "volume-2", "volume-x", muted, 0)
}
