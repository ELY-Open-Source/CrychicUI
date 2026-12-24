package feedback

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Connection is online, reconnecting or offline.
type Connection uint8

// The three connection states.
const (
	Online Connection = iota
	Reconnecting
	Offline
)

// ConnectionStatusOptions tune a ConnectionStatus; empty copy reads English.
type ConnectionStatusOptions struct {
	Online, Reconnecting, Offline string
}

// ConnectionStatus is a colored dot and text; reconnecting pulses.
func ConnectionStatus(state func() Connection, o ConnectionStatusOptions) ui.Element {
	needed("ConnectionStatus", "", "state", state)
	def(&o.Online, "Online")
	def(&o.Reconnecting, "Reconnecting")
	def(&o.Offline, "Offline")
	now := upTo(state, Offline, "feedback: unknown Connection")
	texts := [3]string{o.Online, o.Reconnecting, o.Offline}
	tints := [3]s.Color{s.Palette.Success, s.Palette.Warning, s.Palette.TextMuted}
	text := func() string { return texts[now.Get()] }
	root := ui.Box().BaseStyle(across, s.Gap(8)).Style(atStart).Role(ui.RoleStatus).Label(text)
	return root.Children(func() {
		beat := pulseWhile(func() bool { return now.Get() == Reconnecting }, fades, 1, 0.35, 1, time.Second, ui.Bounce(ui.EaseInOut))
		ui.Box().BaseStyle(s.Size(8, 8)).
			Style(s.Radius(999), eased, s.Background(func() s.Color { return tints[now.Get()] }), ui.LiveOpacity(beat))
		ui.Text(text).ContentTransition(ui.ContentTransition{}).Style(s.FontSize(kit.Rem(0.85)))
	})
}
