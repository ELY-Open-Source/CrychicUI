package choice

import (
	"github.com/egoist/mygo/ui"
)

// LockToggle is a lock whose shackle lifts as it opens.
func LockToggle(label string, unlocked *ui.Signal[bool]) ui.Element {
	return iconToggle("LockToggle", label, "lock", "lock-open", unlocked, 2)
}
