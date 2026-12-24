package game

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MemoryOptions word the game; Turns, if set, counts cards turned.
type MemoryOptions struct {
	Moves, Done, Hidden string
	Columns             int
	Turns               *ui.Signal[int]
}

// deck is the cards' faces and which are matched.
type deck struct {
	faces   []string
	matched []bool
}

func (d deck) check() {
	if len(d.faces) < 4 || len(d.faces)%2 == 1 || len(d.matched) != len(d.faces) {
		panic(badDeck(len(d.faces)))
	}
	count := map[string]int{}
	for _, f := range d.faces {
		count[f]++
	}
	// Card order keeps the named face stable.
	for _, f := range d.faces {
		if f == "" || count[f] != 2 {
			panic(fmt.Sprintf("game: Memory face %q appears %d times, not twice", f, count[f]))
		}
	}
	for i := range d.faces {
		if d.matched[i] && !d.matched[pair(d.faces, i)] {
			panic(fmt.Sprintf("game: Memory card %d is matched without its pair", i))
		}
	}
}

func badDeck(n int) string {
	return fmt.Sprintf("game: Memory needs an even count of at least 4 faces and a matched flag each, got %d", n)
}

// Memory turns cards to find pairs; cues Swipe, Success.
func Memory[L ui.ListValue[string]](faces L, matched *ui.Signal[[]bool], o MemoryOptions) ui.Element {
	def(&o.Moves, "%d moves")
	read := kit.List[string](faces)
	if read == nil {
		panic(badDeck(0))
	}
	if matched == nil || o.Columns < 0 {
		panic(badDeck(len(ui.Untrack(read))))
	}
	now := ui.NewMemoFunc(func() deck {
		d := deck{read(), matched.Get()}
		if o.Turns != nil && o.Turns.Get() < 0 {
			panic(badDeck(len(d.faces)))
		}
		d.check()
		return d
	}, nil)
	def(&o.Done, "All pairs in %d moves")
	def(&o.Hidden, "Card %d")
	if o.Columns == 0 {
		o.Columns = 4
	}
	open, moves, later := ui.NewSignalFunc([]int(nil), slices.Equal), ui.NewSignal(0), timer()
	root := card(s.Gap(12), s.Padding(16)).Role(ui.RoleGroup)
	turn := func(i int) {
		d := now.Peek()
		if len(open.Peek()) >= 2 || slices.Contains(open.Peek(), i) || d.matched[i] {
			return
		}
		up := append(slices.Clone(open.Peek()), i)
		cue, edited := sound.Swipe, false
		if len(up) == 2 {
			moves.Set(moves.Peek() + 1)
			if d.faces[up[0]] == d.faces[up[1]] {
				all := slices.Clone(d.matched)
				all[up[0]], all[up[1]] = true, true
				matched.Set(all)
				up, cue, edited = nil, sound.Success, true
			} else {
				later(800*time.Millisecond, func() { open.Set(nil) })
			}
		}
		open.Set(up)
		if o.Turns != nil && o.Turns.Peek() < math.MaxInt {
			o.Turns.Set(o.Turns.Peek() + 1)
			edited = true
		}
		if edited {
			root.SetChanged()
		}
		sound.Play(cue)
		kit.Log("Memory", "turned", "card", i, "moves", moves.Peek())
	}
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			glyph("brain", 16).Style(inked(s.Palette.Accent))
			ui.Show(func() bool { return !slices.Contains(now.Get().matched, false) }, func() {
				kit.Arrive(kit.Chip(func() string { return fmt.Sprintf(o.Done, moves.Get()) }, s.Palette.Success), popping, 0)
			}, func() {
				kit.Numeric(func() string { return fmt.Sprintf(o.Moves, moves.Get()) }).Style(rem(0.8), bold, kept)
			})
		})
		ui.Box().BaseStyle(s.Columns(s.Repeat(o.Columns, s.Fr(1))), s.Gap(8)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			places(always(0), func() int { return len(now.Get().faces) }, func(i int) {
				card := memoryCard{
					face:    func() string { return at(now.Get().faces, i) },
					matched: func() bool { return at(now.Get().matched, i) },
				}
				card.up = ui.NewMemo(func() bool { return card.matched() || slices.Contains(open.Get(), i) }).Get
				arrive(card.build(fmt.Sprintf(o.Hidden, i+1))).OnClick(func() { turn(i) })
			})
		})
	})
}

// at is all[i], or zero for a leaving card.
func at[T any](all []T, i int) (v T) {
	if i < len(all) {
		v = all[i]
	}
	return v
}

type memoryCard struct {
	face        func() string
	matched, up func() bool
}

// build makes a card that swaps faces edge-on.
func (m memoryCard) build(hidden string) ui.Element {
	ink := either(m.matched, s.Palette.Success, s.Palette.Accent)
	ground := func(down s.Color) func() s.Color { return either(m.up, s.Palette.Background, down) }
	b := kit.Press(ui.ButtonBase().Style(s.AspectRatio(0.8), s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(ink),
		fill(ground(s.Palette.Accent), ground(s.Palette.AccentHover)))).Disabled(m.matched).
		Label(func() string {
			if m.up() {
				return m.face()
			}
			return hidden
		})
	return b.Children(func() {
		ui.DynamicOn(m.up, func(up bool) {
			k := ui.Keyframes([]ui.Keyframe{{}, {At: 220 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			ui.Box().Style(centered, filled, s.Height(s.Fill),
				ui.LivePose(func() s.Transform { return s.Transform{ScaleX: max(0.05, k.Get())} })).Children(func() {
				if up {
					// The mark is read once: a card leaving has none.
					glyph(ui.Untrack(m.face), 24).Style(s.TextColor(ink))
				} else {
					glyph("sparkles", 16).Style(inked(s.Palette.AccentText.Alpha(0.6)))
				}
			})
		})
	})
}

// pair is the other card showing face i.
func pair(faces []string, i int) int {
	for j, f := range faces {
		if j != i && f == faces[i] {
			return j
		}
	}
	return -1
}
