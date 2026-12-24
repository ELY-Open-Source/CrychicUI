package game

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReadyCheckOptions word the check; Count takes ready and total.
type ReadyCheckOptions struct{ Title, Ready, NotReady, Count, All string }

// ReadyCheck toggles your ready mark beside the others'; cue Select.
func ReadyCheck[L ui.ListValue[Seat]](others L, ready *ui.Signal[bool], o ReadyCheckOptions) ui.Element {
	def(&o.Title, "Ready check")
	bad := fmt.Sprintf("game: ReadyCheck %q needs your state and at most 15 others", o.Title)
	read := kit.List[Seat](others)
	if ready == nil || read == nil {
		panic(bad)
	}
	now := checked(read, seatID, fmt.Sprintf("game: ReadyCheck %q", o.Title), func(all []Seat) {
		if len(all) > 15 {
			panic(bad)
		}
		unique("ReadyCheck", names(all, func(p Seat) string { return p.Name }))
	})
	def(&o.Ready, "Ready")
	def(&o.NotReady, "Not ready")
	def(&o.Count, "%d of %d ready")
	def(&o.All, "Everyone is ready")
	count := func() int {
		if ready.Get() {
			return readySeats(now.Get()) + 1
		}
		return readySeats(now.Get())
	}
	total := func() int { return len(now.Get()) + 1 }
	everyone := func() bool { return count() == total() }
	root := card(s.Gap(16), s.Padding(16)).Role(ui.RoleGroup).Label(o.Title)
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			glyph("users", 16).Style(inked(s.Palette.Accent))
			ui.Text(o.Title).Style(rem(0.9), bold, restLine)
			ui.Show(everyone, func() { kit.Arrive(kit.Chip(o.All, s.Palette.Success), popping, 0) }, func() {
				kit.Chip(func() string { return fmt.Sprintf(o.Count, count(), total()) }, s.Palette.Warning)
			})
		})
		meter(o.Title, func() float64 { return float64(count()) / float64(total()) },
			ui.AnimateColorTo(either(everyone, s.Palette.Success, s.Palette.Warning), ui.Snappy), 1.5)
		ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(8)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, seatID, func(_ string, _ func() int, player func() Seat) { arrive(seatChip(player)) })
		})
		readyButton(ready, o).OnClick(func() {
			ready.Set(!ready.Peek())
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("ReadyCheck", "ready", ready.Peek())
		})
	})
}

// readyButton asks for ready, or takes it back.
func readyButton(ready *ui.Signal[bool], o ReadyCheckOptions) ui.Element {
	over := blend(s.Palette.Success, s.Palette.Text, 0.15)
	label := either(ready.Get, o.NotReady, o.Ready)
	b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Justify(s.Center), s.Gap(6), s.Padding(10)).Style(filled, s.Radius(kit.Radius(1)),
		s.TextColor(either(ready.Get, s.Palette.Text, s.Palette.Background)),
		fill(either(ready.Get, s.Palette.SurfaceHover, s.Palette.Success), func() s.Color {
			if ready.Get() {
				return s.Palette.SurfaceHover
			}
			return over()
		}))).Label(label).Checked(ready)
	return b.Children(func() {
		ui.DynamicOn(either(ready.Get, "x", "circle-check"), func(mark string) {
			kit.Arrive(glyph(mark, 16), kit.From{Scale: 0.5, Fade: 1}, 0)
		})
		ui.Text(label).Style(rem(0.9), bold, kept)
	})
}

// seatChip is a player's pill with a ready mark.
func seatChip(player func() Seat) ui.Element {
	ready, name := func() bool { return player().Ready }, func() string { return player().Name }
	chip := ui.Box().BaseStyle(across, s.Gap(6), s.Padding(4, 10, 4, 4)).Style(pill, eased,
		s.Background(either(ready, s.Palette.Success.Alpha(0.14), s.Palette.SurfaceHover)))
	return chip.Children(func() {
		display.Avatar(name, nil).Style(s.Size(kit.Space(6)), rem(0.55))
		ui.Text(name).BaseStyle(s.MaxWidth(112)).Style(rem(0.75), bold, kept, s.SingleLine(true))
		ui.DynamicOn(ready, func(on bool) {
			mark, ink := "hourglass", s.Palette.TextMuted
			if on {
				mark, ink = "circle-check", s.Palette.Success
			}
			kit.Arrive(glyph(mark, 14).Style(inked(ink)), kit.From{Scale: 0.5, Fade: 1}, 0)
		})
	})
}
