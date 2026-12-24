package feedback

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SyncState is synced, syncing or failed.
type SyncState uint8

// The three sync states.
const (
	Synced SyncState = iota
	Syncing
	SyncFailed
)

// SyncStatusOptions tune a SyncStatus; empty copy reads English.
type SyncStatusOptions struct {
	Synced, Syncing, Failed string
}

// SyncStatus is a sync icon and text; syncing spins.
func SyncStatus(state func() SyncState, o SyncStatusOptions) ui.Element {
	needed("SyncStatus", "", "state", state)
	def(&o.Synced, "Synced")
	def(&o.Syncing, "Syncing")
	def(&o.Failed, "Sync failed")
	now := upTo(state, SyncFailed, "feedback: unknown SyncState")
	texts := [3]string{o.Synced, o.Syncing, o.Failed}
	tints := [3]s.Color{s.Palette.Success, s.Palette.Accent, s.Palette.Danger}
	marks := [3]*ui.SVG{icon.Must("cloud-check"), icon.Must("refresh-cw"), icon.Must("cloud-alert")}
	text := func() string { return texts[now.Get()] }
	root := ui.Box().BaseStyle(across, s.Gap(6)).Style(atStart).Role(ui.RoleStatus).Label(text)
	return root.Children(func() {
		turn := pulseWhile(func() bool { return now.Get() == Syncing }, moves, 0, 0, 360, time.Second, ui.Linear)
		ui.Icon(func() *ui.SVG { return marks[now.Get()] }).ContentTransition(ui.ContentTransition{}).
			Style(s.Size(16, 16), eased, s.TextColor(func() s.Color { return tints[now.Get()] }), ui.LivePose(ui.AnimatedPose{Rotate: turn}))
		kit.Muted(text).ContentTransition(ui.ContentTransition{}).Style(s.FontSize(kit.Rem(0.85)))
	})
}
