package health

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WaterOptions word the card; Size is millilitres per glass.
type WaterOptions struct {
	Title, Of, Glass, Add string
	Size                  int
}

// intake is glasses drunk of a goal.
type intake struct{ glasses, goal int }

var (
	addBase = s.Of(pillBase, s.Justify(s.Center), s.Padding(8, 0))
	addLook = s.Of(filled, s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.1)), s.TextColor(s.Palette.Accent),
		s.Hover(s.Background(s.Palette.Accent.Alpha(0.2))))
)

// Water fills glasses toward a goal; cue Pop.
func Water[G ui.FloatValue](glasses *ui.Signal[int], goal G, o WaterOptions) ui.Element {
	def(&o.Title, "Water")
	if o.Size == 0 {
		o.Size = 250
	}
	bad := fmt.Sprintf("health: Water %q needs a goal and glasses of 0 to 12, and a glass of 1 to 2000 ml", o.Title)
	if glasses == nil {
		panic(bad)
	}
	target := whole(goal)
	now := ui.NewMemo(func() intake {
		v := intake{glasses.Get(), target()}
		if v.goal < 1 || v.goal > 12 || v.glasses < 0 || v.glasses > 12 || o.Size < 1 || o.Size > 2000 {
			panic(bad)
		}
		return v
	})
	def(&o.Of, "%s of %s ml")
	def(&o.Glass, "Glass %d")
	def(&o.Add, "Add a glass")
	number := grouped()
	root := card(stackBase).Role(ui.RoleGroup)
	set := func(n int) {
		glasses.Set(n)
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("Water", "glasses", "count", n)
	}
	return root.Children(func() {
		ui.Box().BaseStyle(headBase).Style(filled).Children(func() {
			tile("droplets", always(s.Palette.Accent), 11)
			ui.Column().BaseStyle(wordsBase).Style(flexible).Children(func() {
				kit.Muted(o.Title).Style(rem(0.72), fullLine)
				kit.Numeric(func() string {
					return fmt.Sprintf(o.Of, number(now.Get().glasses*o.Size), number(now.Get().goal*o.Size))
				}).Style(rem(1.05), bold, fullLine)
			})
		})
		var twelfth ui.Element
		ui.Box().BaseStyle(across, s.Gap(6)).Style(filled, s.Wrap(true)).Children(func() {
			places(func() int { return max(now.Get().goal, now.Get().glasses) }, func(i int) {
				b := glass(func() bool { return i < now.Get().glasses }).Label(fmt.Sprintf(o.Glass, i+1))
				b.OnClick(func() {
					if i < glasses.Peek() {
						set(i)
					} else {
						set(i + 1)
					}
				})
				if i == 11 {
					twelfth = b
				}
			})
		})
		add := kit.Press(ui.ButtonBase().BaseStyle(addBase).Style(addLook)).Label(o.Add).
			Disabled(func() bool { return now.Get().glasses >= 12 })
		c := ui.Current()
		add.OnClick(func() {
			n := glasses.Peek() + 1
			if n > 12 {
				return
			}
			if n == 12 && add.Focused() {
				// Add turns off under the focus.
				c.Post(func() {
					// The caller may have changed the count since.
					if glasses.Peek() == 12 {
						twelfth.Focus()
					}
				})
			}
			set(n)
		})
		add.Children(func() {
			glyph("plus", 16)
			ui.Text(o.Add).Style(rem(0.82), bold, kept)
		})
	})
}

// glass draws a glass that fills while full.
func glass(full func() bool) ui.Element {
	level := func(on func() bool) func() float32 {
		return func() float32 {
			if on() {
				return 1
			}
			return 0
		}
	}
	hovered := ui.NewSignal(false)
	fill, hover := ui.AnimateTo(level(full), ui.Bouncy), ui.AnimateTo(level(hovered.Get), ui.Snappy)
	b := kit.Press(ui.ButtonBase().BaseStyle(s.Size(36, 48)).Style(kept)).Checked(full).OnHover(hovered.Set)
	ui.Effect(func() {
		fill.Get()
		hover.Get()
		b.Repaint()
	})
	return b.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		var path ui.Path
		inset := r.W * 0.12
		path.MoveTo(r.X+inset*0.5, r.Y+r.H*0.08).LineTo(r.X+r.W-inset*0.5, r.Y+r.H*0.08).
			LineTo(r.X+r.W-inset, r.Y+r.H*0.94).LineTo(r.X+inset, r.Y+r.H*0.94)
		path.Close()
		h := r.H * 0.86 * max(0, min(1, fill.Peek()))
		p.Clip(ui.Rect{X: r.X, Y: r.Y + r.H*0.94 - h, W: r.W, H: h}, 0, func() { p.FillPath(&path, s.Palette.Accent.Alpha(0.75)) })
		p.StrokePath(&path, r.W/18, mixed(p.Theme(), s.Palette.Border, s.Palette.Accent, 0.4+0.6*hover.Peek()))
	}))
}
