package game

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mark is a tic-tac-toe cell.
type Mark int

const (
	Blank Mark = iota
	MarkX
	MarkO
)

// TicTacToeOptions word the game; Taken takes a cell and mark.
type TicTacToeOptions struct {
	Turn, Win, Draw, Reset, Cell, Taken string
	Marks                               [2]string
}

var (
	lines    = [8][3]int{{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, {0, 3, 6}, {1, 4, 7}, {2, 5, 8}, {0, 4, 8}, {2, 4, 6}}
	markInks = [3]s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Danger}
)

// round is a checked board with winner and next mark.
type round struct {
	board     [9]Mark
	won, next Mark
	line      int
	full      bool
}

func roundOf(board [9]Mark) round {
	xs, os := 0, 0
	for i, m := range board {
		switch m {
		case MarkX:
			xs++
		case MarkO:
			os++
		case Blank:
		default:
			panic(fmt.Sprintf("game: TicTacToe cell %d holds %d", i, m))
		}
	}
	if xs != os && xs != os+1 {
		panic(fmt.Sprintf("game: TicTacToe has %d X and %d O; X moves first", xs, os))
	}
	v := round{board: board, next: MarkX, full: xs+os == 9}
	if xs > os {
		v.next = MarkO
	}
	v.won, v.line = winner(board)
	return v
}

// TicTacToe draws its win line; cues Pop, Success.
func TicTacToe(board *ui.Signal[[9]Mark], o TicTacToeOptions) ui.Element {
	if board == nil {
		panic("game: TicTacToe needs a board")
	}
	now := ui.NewMemo(func() round { return roundOf(board.Get()) })
	def(&o.Turn, "%s to move")
	def(&o.Win, "%s wins")
	def(&o.Draw, "Draw")
	def(&o.Reset, "New game")
	def(&o.Cell, "Cell %d")
	def(&o.Taken, "Cell %d, %s")
	if o.Marks == [2]string{} {
		o.Marks = [2]string{"X", "O"}
	}
	root := card(stageBase).Role(ui.RoleGroup)
	move := func(i int) {
		v := now.Peek()
		if v.won != Blank || v.board[i] != Blank {
			return
		}
		v.board[i] = v.next
		board.Set(v.board)
		root.SetChanged()
		if w, _ := winner(v.board); w != Blank {
			sound.Play(sound.Success)
		} else {
			sound.Play(sound.Pop)
		}
		kit.Log("TicTacToe", "moved", "cell", i, "mark", v.next)
	}
	type news struct {
		text string
		ink  s.Color
	}
	return root.Children(func() {
		ui.DynamicOn(func() news {
			switch v := now.Get(); {
			case v.won != Blank:
				return news{fmt.Sprintf(o.Win, o.Marks[v.won-1]), markInks[v.won]}
			case v.full:
				return news{o.Draw, s.Palette.TextMuted}
			default:
				return news{fmt.Sprintf(o.Turn, o.Marks[v.next-1]), markInks[v.next]}
			}
		}, func(v news) { kit.Arrive(ui.Text(v.text).Style(bold, kept, inked(v.ink)), kit.From{Y: 4, Fade: 1}, 0) })
		ui.Box().BaseStyle(s.Size(232)).Style(kept).Children(func() {
			for i := range 9 {
				ui.DynamicOn(func() Mark { return now.Get().board[i] }, func(m Mark) {
					spot := s.Of(placed, s.Left(kit.Space(float32(i%3)*20)), s.Top(kit.Space(float32(i/3)*20)), s.Radius(kit.Radius(1)))
					// Taken cells are not buttons, so stay undimmed.
					if m != Blank {
						ui.Box().BaseStyle(s.Size(72)).Style(spot, s.Background(s.Palette.SurfaceHover.Alpha(0.6))).Role(ui.RoleImage).
							Label(fmt.Sprintf(o.Taken, i+1, o.Marks[m-1])).Children(func() { markBox(m) })
						return
					}
					kit.Press(ui.ButtonBase().BaseStyle(s.Size(72)).Style(spot, s.Background(s.Palette.SurfaceHover.Alpha(0.6)),
						s.Hover(s.Background(s.Palette.SurfaceHover)))).Label(fmt.Sprintf(o.Cell, i+1)).
						Disabled(func() bool { return now.Get().won != Blank }).OnClick(func() { move(i) })
				})
			}
			ui.DynamicOn(func() int { return now.Get().line }, func(line int) {
				if line >= 0 {
					winLine(line, markInks[now.Peek().won])
				}
			})
		})
		b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Justify(s.Center), s.Padding(6, 16)).Style(quietLook)).Label(o.Reset)
		b.OnClick(func() {
			if board.Peek() != [9]Mark{} {
				board.Set([9]Mark{})
				root.SetChanged()
			}
			sound.Play(sound.Pop)
			kit.Log("TicTacToe", "reset")
		}).Children(func() { ui.Text(o.Reset).Style(rem(0.8), bold, kept) })
	})
}

// winLine strikes a won line through.
func winLine(line int, ink s.Color) {
	draw := ui.Keyframes([]ui.Keyframe{{}, {At: 400 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	over := ui.Box().BaseStyle(s.Size(232)).Style(placed, s.Left(0), s.Top(0))
	repaint(over, draw.Get)
	over.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		u := r.W / 58
		center := func(i int) (x, y float32) { return r.X + (float32(i%3)*20+9)*u, r.Y + (float32(i/3)*20+9)*u }
		var path ui.Path
		x0, y0 := center(lines[line][0])
		x1, y1 := center(lines[line][2])
		path.MoveTo(x0, y0).LineTo(x1, y1)
		p.StrokePath(path.Trim(0, draw.Peek()), 1.25*u, ink.Alpha(0.85))
	}))
}

// markBox draws an X or O that draws in.
func markBox(m Mark) {
	box, ink := ui.Box().BaseStyle(s.Size(72)), markInks[m]
	draw := ui.Keyframes([]ui.Keyframe{{}, {At: 260 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	repaint(box, draw.Get)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		in, w, k := r.W*0.28, r.W/14.4, draw.Peek()
		if m == MarkO {
			p.StrokePath(ring(r.X+r.W/2, r.Y+r.H/2, r.W/2-in).Trim(0, k), w, ink)
			return
		}
		var a, b ui.Path
		a.MoveTo(r.X+in, r.Y+in).LineTo(r.X+r.W-in, r.Y+r.H-in)
		b.MoveTo(r.X+r.W-in, r.Y+in).LineTo(r.X+in, r.Y+r.H-in)
		p.StrokePath(a.Trim(0, min(1, k*2)), w, ink)
		p.StrokePath(b.Trim(0, max(0, k*2-1)), w, ink)
	})
}

// winner is the mark holding a line and that line.
func winner(board [9]Mark) (Mark, int) {
	for i, l := range lines {
		if m := board[l[0]]; m != Blank && board[l[1]] == m && board[l[2]] == m {
			return m, i
		}
	}
	return Blank, -1
}
