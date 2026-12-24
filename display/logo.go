package display

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	glyphBase = s.Of(s.Size(20, 20), s.TextColor(s.Palette.Accent))
	turningIn = []ui.Keyframe{{Value: -90}, {At: 200 * time.Millisecond, Value: 0, Ease: ui.EaseOut}}
)

// Logo is a mark and wordmark; the mark turns in.
func Logo(mark, wordmark string) ui.Element {
	return ui.Box().BaseStyle(valueBase).Children(func() {
		ui.Icon(icon.Must(mark)).BaseStyle(glyphBase).Style(ui.LivePose(ui.AnimatedPose{Rotate: ui.Keyframes(turningIn)}))
		ui.Text(wordmark).Style(s.FontWeight(s.Bold), s.FontSize(kit.Rem(1.1)))
	})
}
