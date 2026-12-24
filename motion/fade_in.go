package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

var refade = replay(200*time.Millisecond, ui.EaseOut)

// FadeIn fades content in when built and when run changes.
func FadeIn(run func() uint64, content func()) ui.Element {
	if content == nil {
		panic("motion: FadeIn needs content")
	}
	return ui.Box().Style(ui.LiveOpacity(replays("FadeIn", run, refade))).Children(content)
}
