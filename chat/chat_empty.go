package chat

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	emptyBase = s.Of(s.Align(s.Center), s.Gap(8), s.Padding(32))
	actBase   = s.Of(centered, kept, s.Padding(6, 16), s.Margin(8, 0, 0, 0))
)

// ChatEmpty is an empty chat with a wave.
func ChatEmpty(title, text, action string, onAction func()) ui.Element {
	if title == "" || action == "" {
		panic(fmt.Sprintf("chat: ChatEmpty %q needs a title and an action", title))
	}
	need(fmt.Sprintf("ChatEmpty %q", title), "onAction", onAction)
	return ui.Column().BaseStyle(emptyBase).Style(filled).Role(ui.RoleGroup).Label(title).Children(func() {
		phase, side := looping(1600*time.Millisecond), kit.Space(10)
		ui.Icon(icon.Must("hand")).Style(accent, s.Width(side), s.Height(side), ui.LivePose(func() s.Transform {
			return s.Transform{Rotate: 14 * float32(math.Sin(2*math.Pi*float64(phase.Get())))}
		}))
		ui.Text(title).Style(bold, rem(1.1))
		if text != "" {
			note(text, 0.9)
		}
		kit.OnClick(pressable(actBase, action, pill, solid), sound.Tap, func() {
			kit.Log("ChatEmpty", "acted")
			onAction()
		}).Children(func() { ui.Text(action).Style(bold, oneLine) })
	})
}
