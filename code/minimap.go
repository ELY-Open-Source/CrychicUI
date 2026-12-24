package code

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// MinimapOptions tune a Minimap.
type MinimapOptions struct {
	// Height of the strip; zero gives the default.
	Height float32
}

// mapCols is how many columns the strip's width shows.
const mapCols = 80

// mapRun is one colored token of a minimap line.
type mapRun struct {
	line, col, n int
	token        token
}

// Minimap draws a file's tokens small under a viewport box.
func Minimap(label, lang, code string, visible int, at *ui.Signal[int], o MinimapOptions) ui.Element {
	lines := linesOf(code)
	n := len(lines)
	bad := func(got int) string {
		return fmt.Sprintf("code: Minimap %q needs code, a window and a start, got %d of %d", label, got, n)
	}
	if at == nil {
		panic(bad(-1))
	}
	if label == "" || code == "" || visible < 1 || visible > n {
		panic(bad(at.Peek()))
	}
	checked(func() {
		if v := at.Get(); v < 0 || v > n-visible {
			panic(bad(v))
		}
	})
	height := size("Minimap", o.Height, 60)
	root := kit.Press(ui.ButtonBase().Label(label).Role(ui.RoleSlider).Range(0, float64(n-visible), func() float64 { return float64(at.Get()) })).
		Style(fixed, clip, rounded(), s.Background(s.Palette.Surface), framed, s.Width(kit.Space(24)), s.Height(height))
	drawMap(root, mapRuns(lang, lines), n, visible, at)
	set := func(to int) bool {
		if to = max(0, min(n-visible, to)); to == at.Peek() {
			return false
		}
		at.Set(to)
		root.SetChanged()
		return true
	}
	// A press jumps, a drag steps, the release sounds.
	var from, rest float32
	held, moved := false, false
	root.OnPointer(func(ev ui.PointerEvent) {
		tall := root.LayoutBounds().H
		switch {
		case ev.Kind == ui.PointerPress && ev.Button == 0 && tall > 0:
			held, from, rest = true, ev.Window.Y, 0
			moved = set(int(ev.Y/tall*float32(n)) - visible/2)
		case ev.Kind == ui.PointerMove && held && tall > 0:
			rest += (ev.Window.Y - from) * float32(n) / tall
			from = ev.Window.Y
			steps := int(rest)
			rest -= float32(steps)
			moved = set(at.Peek()+steps) || moved
		case ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel:
			if moved {
				sound.Play(sound.Tick)
				kit.Log("Minimap", "changed", "value", at.Peek())
			}
			held, moved = false, false
		}
	})
	return root.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		to, event := at.Peek(), ""
		switch k.Key {
		case ui.KeyDown, ui.KeyRight:
			to, event = to+1, "down"
		case ui.KeyUp, ui.KeyLeft:
			to, event = to-1, "up"
		case ui.KeyPageDown:
			to, event = to+visible, "pagedown"
		case ui.KeyPageUp:
			to, event = to-visible, "pageup"
		case ui.KeyHome:
			to, event = 0, "home"
		case ui.KeyEnd:
			to, event = n-visible, "end"
		default:
			return false
		}
		if set(to) {
			sound.Play(sound.Tick)
			kit.Log("Minimap", event, "at", at.Peek())
		}
		return true
	})
}

// drawMap paints the runs and the viewport box on root.
func drawMap(root ui.Element, runs []mapRun, n, visible int, at *ui.Signal[int]) {
	c := ui.Current()
	frac := ui.AnimateTo(func() float32 { return float32(at.Get()) / float32(n) }, ui.Snappy)
	span, space, radius := float32(visible)/float32(n), kit.Space(1), kit.Radius(1)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		kit.Inside(ui.Untrack(radius), func(p *ui.Painter, r ui.Rect) {
			th, sp := editor.DefaultTheme(ui.Untrack(c.Theme)), ui.Untrack(space)
			pad := 1.5 * sp
			lh := r.H / float32(n)
			cw := (r.W - 2*pad) / mapCols
			for _, run := range runs {
				if w := min(float32(run.n), float32(mapCols-run.col)) * cw; w > 0 {
					p.Fill(ui.Rect{X: r.X + pad + float32(run.col)*cw, Y: r.Y + float32(run.line)*lh + lh*0.15, W: w, H: max(lh*0.7, 1)},
						run.token.ink(th).Alpha(0.7), 0)
				}
			}
			box := ui.Rect{X: r.X, Y: r.Y + r.H*frac.Peek(), W: r.W, H: max(r.H*span, 2*sp)}
			p.Fill(box, s.Palette.Accent.Alpha(0.14), 0)
			p.Border(box, s.Palette.Accent.Alpha(0.5), 1, 0)
		})(p, r)
	})
	ui.Effect(func() {
		c.Theme()
		frac.Get()
		root.Repaint()
	})
}

// mapRuns cuts highlighted lines into colored non-blank runs.
func mapRuns(lang string, lines []string) []mapRun {
	var out []mapRun
	for i, toks := range tokenize(lang, lines) {
		col := 0
		for _, tk := range toks {
			for _, word := range strings.SplitAfter(tk.text, " ") {
				if k := utf8.RuneCountInString(strings.TrimRight(word, " ")); k > 0 && col < mapCols {
					out = append(out, mapRun{line: i, col: col, n: k, token: tk})
				}
				col += utf8.RuneCountInString(word)
			}
		}
	}
	return out
}
