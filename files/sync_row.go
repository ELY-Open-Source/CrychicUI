package files

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SyncState is a file's synchronization state.
type SyncState uint8

// Sync states.
const (
	Synced SyncState = iota
	Syncing
	SyncFailed
)

// SyncRowOptions name the sync states.
type SyncRowOptions struct{ Done, Working, Failed string }

// SyncRow shows a file's sync state, spinning while syncing.
func SyncRow(item FileItem, state func() SyncState, o SyncRowOptions) ui.Element {
	validFile("SyncRow", item)
	bad := fmt.Sprintf("files: SyncRow %q needs a known state", item.Name)
	if state == nil {
		panic(bad)
	}
	now := checked(state, func(v SyncState) bool { return v <= SyncFailed }, bad)
	def(&o.Done, "Synced")
	def(&o.Working, "Syncing")
	def(&o.Failed, "Sync failed")
	names := [...]string{o.Done, o.Working, o.Failed}
	marks := [...]string{"cloud-check", "refresh-cw", "cloud-alert"}
	colors := [...]s.Color{s.Palette.Success, s.Palette.Accent, s.Palette.Danger}
	root := card().BaseStyle(across, s.Gap(10), s.Padding(8, 8, 8, 10)).Role(ui.RoleGroup).Label(item.Name)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		fileTile(fixed(item), kit.Space(8))
		ui.Column().Style(grown).Children(func() {
			text(item.Name, 0.85, filled, single)
			ui.Box().BaseStyle(across, s.Gap(6)).Children(func() {
				sizeText(fixed(item.Size), 0.75)
				if item.Path != "" {
					between(0.75)
					muted(item.Path, 0.75, s.MinWidth(0), single)
				}
			})
		})
		pill := ui.Box().BaseStyle(line, s.Gap(6), s.Padding(4, 10)).Style(round, snappy,
			s.Background(func() s.Color { return colors[now.Get()].Alpha(0.12) }), s.TextColor(func() s.Color { return colors[now.Get()] }))
		pill.Children(func() {
			turn := looping(func() bool { return now.Get() == Syncing }, time.Second, ui.Linear, 360)
			swap(func() string { return marks[now.Get()] }, 14, ui.LivePose(ui.AnimatedPose{Rotate: turn}))
			text(func() string { return names[now.Get()] }, 0.75, bold, whole).ContentTransition(ui.ContentTransition{})
		})
	})
}

// looping runs from 0 to end each period while on.
func looping(on func() bool, period time.Duration, ease ui.Easing, end float32) *ui.Animated {
	x := ui.NewAnimated(0, ui.Animation{})
	ui.Watch(on, func(now, _ bool) {
		if now {
			x.Play([]ui.Keyframe{{}, {At: period, Value: end, Ease: ease}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
			return
		}
		x.Jump(0)
	})
	return x
}
