package game

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SlidePuzzleOptions word the puzzle; Moves takes a count.
type SlidePuzzleOptions struct{ Moves, Solved, Tile string }

// tray is checked tiles, n a side, 0 the gap.
type tray struct {
	tiles  []int
	n, gap int
}

func trayOf(tiles []int) tray {
	n := 0
	for n*n < len(tiles) {
		n++
	}
	if n*n != len(tiles) || n < 3 || n > 5 {
		panic(fmt.Sprintf("game: SlidePuzzle needs 9, 16 or 25 tiles, got %d", len(tiles)))
	}
	seen := make([]bool, n*n)
	for i, v := range tiles {
		if v < 0 || v >= n*n || seen[v] {
			panic(fmt.Sprintf("game: SlidePuzzle tile %d is %d; tiles must be 0 to %d once each", i, v, n*n-1))
		}
		seen[v] = true
	}
	gap := slices.Index(tiles, 0)
	if !solvable(tiles, n, gap) {
		panic("game: SlidePuzzle cannot be solved from this order")
	}
	return tray{tiles, n, gap}
}

// near says place i touches the gap.
func (t tray) near(i int) bool {
	r, col, gr, gc := i/t.n, i%t.n, t.gap/t.n, t.gap%t.n
	return r == gr && (col-gc == 1 || gc-col == 1) || col == gc && (r-gr == 1 || gr-r == 1)
}

// SlidePuzzle slides tiles into the 0 gap; cues Tick, Success.
func SlidePuzzle(tiles *ui.Signal[[]int], o SlidePuzzleOptions) ui.Element {
	def(&o.Moves, "%d moves")
	if tiles == nil {
		panic("game: SlidePuzzle needs tiles")
	}
	now := ui.NewMemoFunc(func() tray { return trayOf(tiles.Get()) }, nil)
	def(&o.Solved, "Solved in %d moves")
	def(&o.Tile, "Tile %d")
	moves, done := ui.NewSignal(0), func() bool { return solved(now.Get().tiles) }
	root := card(s.Gap(12), s.Padding(16), s.Align(s.Center)).Role(ui.RoleGroup)
	slide := func(v int) {
		t := now.Peek()
		i := slices.Index(t.tiles, v)
		if !t.near(i) || solved(t.tiles) {
			return
		}
		all := slices.Clone(t.tiles)
		all[i], all[t.gap] = 0, v
		tiles.Set(all)
		moves.Set(moves.Peek() + 1)
		root.SetChanged()
		if solved(all) {
			sound.Play(sound.Success)
		} else {
			sound.Play(sound.Tick)
		}
		kit.Log("SlidePuzzle", "slid", "tile", v, "moves", moves.Peek())
	}
	return root.Children(func() {
		ui.Show(func() bool { return done() && moves.Get() > 0 }, func() {
			kit.Arrive(kit.Chip(func() string { return fmt.Sprintf(o.Solved, moves.Get()) }, s.Palette.Success), popping, 0)
		}, func() {
			kit.Numeric(func() string { return fmt.Sprintf(o.Moves, moves.Get()) }).Style(rem(0.8), bold, kept)
		})
		side := kit.Space(1)
		span := func() float32 { return side() * (float32(now.Get().n)*16.5 - 1.5) }
		board := ui.Box().Style(kept, s.Width(span), s.Height(span), s.Radius(kit.Radius(1)), s.Background(s.Palette.SurfaceHover.Alpha(0.6)))
		board.Children(func() {
			ui.For(func() []int {
				return slices.DeleteFunc(slices.Clone(now.Get().tiles), func(v int) bool { return v == 0 })
			}, same, func(v int) {
				slideTile(v, now, done).Label(fmt.Sprintf(o.Tile, v)).OnClick(func() { slide(v) })
			})
		})
	})
}

// slideTile is a numbered tile that slides to its place.
func slideTile(v int, now *ui.Memo[tray], done func() bool) ui.Element {
	step, last := kit.Space(16.5), 0
	place := func() int {
		// A tile on its way out keeps its place.
		if i := slices.Index(now.Get().tiles, v); i >= 0 {
			last = i
		}
		return last
	}
	near := func() bool { return now.Get().near(place()) }
	x := ui.AnimateTo(func() float32 { return float32(place()%now.Get().n) * step() }, ui.Snappy)
	y := ui.AnimateTo(func() float32 { return float32(place()/now.Get().n) * step() }, ui.Snappy)
	ink := either(done, s.Palette.Success, s.Palette.Accent)
	ground := func() s.Color {
		if near() || done() {
			return ink().Alpha(0.12)
		}
		return s.Palette.Background
	}
	b := kit.Press(ui.ButtonBase().BaseStyle(centered, s.Size(60)).Style(placed, s.Left(0), s.Top(0), s.Radius(kit.Radius(1)), s.BorderWidth(1),
		s.BorderColor(either(done, s.Palette.Success, s.Palette.Border)),
		fill(ground, func() s.Color {
			if near() {
				return s.Palette.SurfaceHover
			}
			return ground()
		}), ui.LivePose(ui.AnimatedPose{X: x, Y: y})))
	return b.Children(func() {
		kit.Numeric(fmt.Sprint(v)).Style(rem(1.1), bold, kept, s.TextColor(either(done, s.Palette.Success, s.Palette.Text)))
	})
}

// solved says tiles run in order, the gap last.
func solved(tiles []int) bool {
	for i, v := range tiles[:len(tiles)-1] {
		if v != i+1 {
			return false
		}
	}
	return true
}

// solvable checks tile parity against the gap's row.
func solvable(tiles []int, n, gap int) bool {
	inv := 0
	for i, a := range tiles {
		for _, b := range tiles[i+1:] {
			if a != 0 && b != 0 && a > b {
				inv++
			}
		}
	}
	if n%2 == 1 {
		return inv%2 == 0
	}
	fromBottom := n - gap/n
	return (inv+fromBottom)%2 == 1
}
