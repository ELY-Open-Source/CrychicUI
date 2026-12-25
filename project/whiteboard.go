package project

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StickyNote is one whiteboard note at a fractional position.
type StickyNote struct {
	ID, Text string
	X, Y     float64
}

var (
	noteBase = s.Of(s.Direction(s.Vertical), s.Align(s.Stretch), s.Width(144), s.Padding(10))
	noteLook = s.Of(s.Position(s.Absolute), eased, s.BorderWidth(1), s.Cursor(s.CursorGrab), s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.06)}))
	noteHeld = s.Of(s.Scale(1.03), s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: kit.Shade(0.14)}))
)

// Whiteboard moves notes by drag or arrows; cue Drop.
func Whiteboard(notes *ui.Signal[[]StickyNote]) ui.Element {
	const bad = "project: Whiteboard needs notes"
	if notes == nil {
		panic(bad)
	}
	id := func(note StickyNote) string { return note.ID }
	now := ui.NewMemoFunc(func() []StickyNote {
		all := notes.Get()
		if len(all) == 0 {
			panic(bad)
		}
		ids := make([]string, len(all))
		for i, note := range all {
			ids[i] = note.ID
		}
		unique("Whiteboard", ids)
		for _, note := range all {
			if note.Text == "" || note.X < 0 || note.X > 1 || note.Y < 0 || note.Y > 1 || !finite(note.X) || !finite(note.Y) {
				panic(fmt.Sprintf("project: Whiteboard has an invalid note %q", note.ID))
			}
		}
		return all
	}, nil)
	root := ui.Box().BaseStyle(s.Height(320)).Style(filled, s.Radius(kit.Radius(1)), s.Overflow(s.Clip),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
	c := ui.Current()
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		step, dot := r.H/16, r.H/320
		p.Clip(r, min(c.Theme().Radius, r.W/2, r.H/2), func() {
			for y := r.Y + step; y < r.Y+r.H; y += step {
				for x := r.X + step; x < r.X+r.W; x += step {
					p.Fill(ui.Rect{X: x - dot, Y: y - dot, W: 2 * dot, H: 2 * dot}, s.Palette.Border, dot)
				}
			}
		})
	})
	move := func(k string, x, y float64) {
		all := slices.Clone(notes.Peek())
		if i := slices.IndexFunc(all, func(note StickyNote) bool { return note.ID == k }); i >= 0 {
			all[i].X, all[i].Y = x, y
			notes.Set(all)
			root.SetChanged()
		}
	}
	return root.Children(func() {
		rows(now.Get, id, func(k string, note func() StickyNote) {
			stickyNote(root, note, func(x, y float64) { move(k, x, y) })
		})
	})
}

// reach is the furthest share a note may start at.
func reach(room, size float32) float64 {
	if room <= 0 {
		return 1
	}
	return float64(max(0, room-size) / room)
}

// stickyNote stays inside board, as stored or dragged.
func stickyNote(board ui.Element, note func() StickyNote, move func(x, y float64)) {
	ink, held := func() s.Color { return labelInk(note().ID) }, ui.NewSignal(false)
	card := ui.ButtonBase().BaseStyle(noteBase).Style(noteLook, s.Radius(kit.Space(1)), s.Background(tinted(ink, 0.16)),
		s.BorderColor(func() s.Color { return ink().Alpha(0.35) }), s.When(held, noteHeld)).Label(func() string { return note().Text })
	card.Style(s.Left(func() float32 {
		room := board.Size().Get().Width
		return float32(min(reach(room, card.Size().Get().Width), note().X)) * room
	}), s.Top(func() float32 {
		room := board.Size().Get().Height
		return float32(min(reach(room, card.Size().Get().Height), note().Y)) * room
	}))
	// shift moves the note by shares of the board.
	shift := func(dx, dy float64) bool {
		room, size := board.LayoutBounds(), card.LayoutBounds()
		if room.W <= 0 || room.H <= 0 {
			return false
		}
		farX, farY := reach(room.W, size.W), reach(room.H, size.H)
		fromX, fromY := min(farX, note().X), min(farY, note().Y)
		x, y := max(0, min(farX, fromX+dx)), max(0, min(farY, fromY+dy))
		if x == fromX && y == fromY {
			return false
		}
		move(x, y)
		return true
	}
	dropped := func() {
		sound.Play(sound.Drop)
		kit.Log("Whiteboard", "moved", "id", note().ID)
	}
	step := func(dx, dy float64) func() {
		return func() {
			if shift(dx, dy) {
				dropped()
			}
		}
	}
	card.OnShortcut(0, ui.KeyLeft, step(-0.05, 0)).OnShortcut(0, ui.KeyRight, step(0.05, 0)).
		OnShortcut(0, ui.KeyUp, step(0, -0.05)).OnShortcut(0, ui.KeyDown, step(0, 0.05))
	var at ui.Point
	moved := false
	card.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				held.Set(true)
				at, moved = ev.Window, false
			}
		case ui.PointerMove:
			room := board.LayoutBounds()
			if !held.Peek() || room.W <= 0 || room.H <= 0 {
				return
			}
			// The note moves under the pointer: measure in the window.
			dx, dy := ev.Window.X-at.X, ev.Window.Y-at.Y
			at = ev.Window
			moved = shift(float64(dx/room.W), float64(dy/room.H)) || moved
		case ui.PointerRelease, ui.PointerCancel:
			if held.Peek() && moved {
				dropped()
			}
			held.Set(false)
		}
	})
	card.Children(func() { ui.Text(func() string { return note().Text }).Style(rem(0.8), filled) })
}
