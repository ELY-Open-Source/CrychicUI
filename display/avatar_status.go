package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PresenceStatus is a person's availability.
type PresenceStatus int

// Presence states.
const (
	PresenceOffline PresenceStatus = iota
	PresenceOnline
	PresenceAway
	PresenceBusy
)

func (p PresenceStatus) known() bool { return p >= PresenceOffline && p <= PresenceBusy }

func (p PresenceStatus) color() s.Color {
	return [...]s.Color{s.Palette.TextMuted, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}[p]
}

var statusDot = s.Of(s.Position(s.Absolute), s.Size(10, 10), s.Radius(999), s.BorderColor(s.Palette.Background), recolor)

// AvatarStatus adds an animated presence dot to an avatar.
func AvatarStatus[N ui.StringValue](name N, image func() *ui.Bitmap, status func() PresenceStatus) ui.Element {
	who := text(name, "AvatarStatus", "name")
	need(status, named("AvatarStatus", ui.Untrack(who)), "status")
	now := checked(status, PresenceStatus.known, "display: AvatarStatus status out of range")
	return ui.Box().Style(s.AlignSelf(s.Start)).Children(func() {
		avatarCircle(who, image, 40)
		ui.Box().BaseStyle(statusDot).Style(s.Bottom(0), s.Right(0), s.BorderWidth(kit.Space(0.5)),
			s.Background(func() s.Color { return now.Get().color() }))
	})
}
