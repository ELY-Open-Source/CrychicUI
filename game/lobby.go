package game

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Seat is one player in a lobby or ready check.
type Seat struct {
	ID, Name    string
	Ready, Host bool
}

// LobbyOptions word the lobby; Count takes ready and seats.
type LobbyOptions struct{ Title, Count, Waiting, Host, Ready, NotReady string }

func seatID(p Seat) string { return p.ID }

func readySeats(all []Seat) (n int) {
	for _, p := range all {
		if p.Ready {
			n++
		}
	}
	return n
}

// Lobby lists players with ready marks and empty seats.
func Lobby[L ui.ListValue[Seat], N ui.FloatValue](players L, seats N, o LobbyOptions) ui.Element {
	def(&o.Title, "Lobby")
	bad := fmt.Sprintf("game: Lobby %q needs players and at most 16 seats, enough for them", o.Title)
	read, size := kit.List[Seat](players), whole(seats)
	if read == nil {
		panic(bad)
	}
	now := checked(read, seatID, fmt.Sprintf("game: Lobby %q", o.Title), func(all []Seat) {
		if n := size(); len(all) == 0 || n < len(all) || n > 16 {
			panic(bad)
		}
		unique("Lobby", names(all, func(p Seat) string { return p.Name }))
		hosts := 0
		for _, p := range all {
			if p.Host {
				hosts++
			}
		}
		if hosts > 1 {
			panic(fmt.Sprintf("game: Lobby %q has %d hosts", o.Title, hosts))
		}
	})
	def(&o.Count, "%d of %d ready")
	def(&o.Waiting, "Waiting for a player")
	def(&o.Host, "Host")
	def(&o.Ready, "Ready")
	def(&o.NotReady, "Not ready")
	root := card().Role(ui.RoleList).Label(o.Title)
	return root.Children(func() {
		kit.CardHead("users", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Count, readySeats(now.Get()), size()) },
				either(func() bool { return readySeats(now.Get()) == size() }, s.Palette.Success, s.Palette.Warning))
		})
		ui.Column().BaseStyle(s.Gap(4), s.Padding(8)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, seatID, func(_ string, _ func() int, player func() Seat) { arrive(lobbySeat(player, o)) })
			places(func() int { return len(now.Get()) }, size, func(int) { arrive(emptySeat(o.Waiting)) })
		})
	})
}

// lobbySeat is a player's row.
func lobbySeat(player func() Seat, o LobbyOptions) ui.Element {
	ready, name := func() bool { return player().Ready }, func() string { return player().Name }
	set := s.Palette.Success.Alpha(0.06)
	row := ui.Box().BaseStyle(across, s.Gap(12), s.Padding(8)).Style(filled, eased, s.Radius(kit.Radius(1)),
		fill(either(ready, set, s.Palette.Background), either(ready, set, s.Palette.SurfaceHover)))
	return row.Children(func() {
		display.Avatar(name, nil).Style(s.Size(kit.Space(8)))
		ui.Text(name).Style(rem(0.85), bold, s.MinWidth(0), s.SingleLine(true))
		ui.Show(func() bool { return player().Host }, func() {
			ui.Box().BaseStyle(across, s.Gap(4)).Style(kept, inked(s.Palette.Warning)).Children(func() {
				glyph("crown", 14)
				ui.Text(o.Host).Style(rem(0.68), bold, kept)
			})
		})
		ui.Box().Style(s.Grow(1))
		ui.DynamicOn(ready, func(on bool) {
			ink, mark, text := s.Palette.TextMuted, "hourglass", o.NotReady
			if on {
				ink, mark, text = s.Palette.Success, "circle-check", o.Ready
			}
			tag := ui.Box().BaseStyle(across, s.Gap(4), s.Padding(2, 8)).Style(pill, kept, s.Background(ink.Alpha(0.12)), inked(ink))
			kit.Arrive(tag, popping, 0).Children(func() {
				glyph(mark, 14)
				ui.Text(text).Style(rem(0.72), bold, kept)
			})
		})
	})
}

// emptySeat is a dashed row that brightens as it waits.
func emptySeat(waiting string) ui.Element {
	return ui.Box().BaseStyle(across, s.Gap(12), s.Padding(8)).Style(filled, s.Radius(kit.Radius(1)),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.BorderStyle(s.Dashed)).Children(func() {
		wait := ui.Keyframes([]ui.Keyframe{{}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}},
			ui.KeyframeOptions{Repeat: 1, Alternate: true, NonMotion: true})
		d := ui.Box().BaseStyle(centered, s.Size(32)).Style(kept, pill, s.Background(s.Palette.SurfaceHover),
			ui.LiveOpacity(func() float32 { return 0.5 + 0.5*wait.Get() }))
		d.Children(func() { glyph("user-plus", 14).Style(inked(s.Palette.TextMuted)) })
		kit.Muted(waiting).Style(rem(0.8), restLine)
	})
}
