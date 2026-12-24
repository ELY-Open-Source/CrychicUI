package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PlayButtonOptions tune a PlayButton.
type PlayButtonOptions struct {
	// Label names the action.
	Label string
}

// PlayButton crosses play and pause icons when toggled.
func PlayButton(playing *ui.Signal[bool], o PlayButtonOptions) ui.Element {
	if playing == nil {
		panic("button: PlayButton needs state")
	}
	if o.Label == "" {
		o.Label = "Play"
	}
	b := square(o.Label).Checked(playing).Style(start, surface, s.Radius(999))
	return toggles(b, playing, "PlayButton", "playing").Children(func() { swapping(pick(playing, "pause", "play")) })
}
