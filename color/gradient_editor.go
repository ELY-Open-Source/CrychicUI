package color

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GradientEditorOptions tune a GradientEditor.
type GradientEditorOptions struct {
	// Stop names each handle; it formats the stop's percent.
	Stop string
}

var (
	handleLook = s.Of(s.Position(s.Absolute), s.Top(0), s.Radius(999), s.BorderWidth(2), s.BorderColor(s.Palette.Text),
		s.Cursor(s.CursorGrab), snappy)
	// The rail holds the handles' left edges, not their middles.
	railBase = s.Size(288, 20)
	railLook = s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0))
)

// GradientEditor drags stops along a bar; a click adds one.
func GradientEditor(label string, stops *ui.Signal[[]ui.GradientStop], o GradientEditorOptions) ui.Element {
	const need = "color: GradientEditor needs a label and two stops"
	if label == "" || stops == nil {
		panic(need)
	}
	read := func() []ui.GradientStop {
		all := stops.Get()
		if len(all) < 2 {
			panic(need)
		}
		for i, stop := range all {
			if !(stop.At >= 0 && stop.At <= 1) {
				panic(fmt.Sprintf("color: GradientEditor stop %d is at %v, outside 0 to 1", i, stop.At))
			}
		}
		return all
	}
	ui.Untrack(read)
	def(&o.Stop, "Stop at %.0f%%")
	c := ui.Current()
	root := ui.Column().BaseStyle(s.Align(s.Center), s.Gap(4)).Style(start).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		bar := kit.Press(ui.ButtonBase().BaseStyle(s.Size(288, 32)).Label(label)).
			Style(s.NoShrink(true), s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		over, x := false, float32(0)
		bar.OnHover(func(in bool) { over = in }).OnPointerMove(func(px, _ float32) { x = px })
		bar.OnPointer(func(ev ui.PointerEvent) { over, x = true, ev.X })
		kit.OnClick(bar, sound.Pop, func() {
			at := float32(0.5)
			if over {
				at = max(0, min(x/bar.LayoutBounds().W, 1))
			}
			all := stops.Peek()
			stops.Set(append(slices.Clone(all), ui.GradientStop{Color: sample(c.Theme(), all, at), At: at}))
			root.SetChanged()
			kit.Log("GradientEditor", "added", "stops", len(all)+1)
		})
		ui.Effect(func() {
			read()
			bar.Repaint()
		})
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Clip(r, p.Theme().Radius, func() {
				checker(p, r)
				p.FillGradient(r, ui.LinearGradient{Angle: 90, Stops: sorted(stops.Peek())}, 0)
			})
		})
		ui.Box().BaseStyle(s.Size(288+20, 20)).Children(func() {
			rail := ui.Box().BaseStyle(railBase).Style(railLook)
			rail.Children(func() {
				ui.For(func() []int { return places(len(read())) }, func(i int) int { return i },
					func(i int) { handle(root, rail, stops, i, o.Stop) })
			})
		})
	})
}

// handle is one draggable stop; it cues Drop.
func handle(root, rail ui.Element, stops *ui.Signal[[]ui.GradientStop], i int, name string) {
	stop := func() ui.GradientStop { return nth(stops.Get(), i) }
	move := func(at float32) {
		all := slices.Clone(stops.Peek())
		if at = max(0, min(at, 1)); at == all[i].At {
			return
		}
		all[i].At = at
		stops.Set(all)
		root.SetChanged()
	}
	b := ui.Box().BaseStyle(s.Size(20, 20)).Focusable().Role(ui.RoleSlider).
		Label(func() string { return fmt.Sprintf(name, stop().At*100) }).
		Range(0, 1, func() float64 { return float64(stop().At) })
	var last float32
	held := drag(b, func(ev ui.PointerEvent) {
		x, _, _ := rail.WindowToLocal(ev.Window.X, ev.Window.Y)
		if ev.Kind == ui.PointerMove {
			move(stops.Peek()[i].At + (x-last)/rail.LayoutBounds().W)
		}
		last = x
	})
	ui.Watch(held.Get, func(on, was bool) {
		if was && !on {
			sound.Play(sound.Drop)
			kit.Log("GradientEditor", "dropped", "stop", i)
		}
	})
	b.OnKey(func(k ui.KeyEvent) bool {
		step := float32(0.01)
		if k.Key == ui.KeyLeft {
			step = -step
		}
		if k.Mods != 0 || k.Key != ui.KeyLeft && k.Key != ui.KeyRight {
			return false
		}
		move(float32(math.Round(float64((stops.Peek()[i].At+step)*100))) / 100)
		sound.Play(sound.Drop)
		return true
	})
	b.Style(handleLook, s.Left(func() s.Length { return s.Percent(stop().At * 100) }),
		s.Background(func() s.Color { return stop().Color }), s.When(held, s.Scale(1.2)))
}

// sorted copies stops in order along the bar.
func sorted(stops []ui.GradientStop) []ui.GradientStop {
	out := slices.Clone(stops)
	slices.SortStableFunc(out, func(a, b ui.GradientStop) int { return cmp.Compare(a.At, b.At) })
	return out
}

// sample is the gradient's color at at, in theme t.
func sample(t *ui.Theme, stops []ui.GradientStop, at float32) s.Color {
	all := sorted(stops)
	if at <= all[0].At {
		return all[0].Color
	}
	for i := 1; i < len(all); i++ {
		a, b := all[i-1], all[i]
		if at <= b.At {
			return t.Resolve(a.Color).Mix(t.Resolve(b.Color), (at-a.At)/max(b.At-a.At, 1e-6))
		}
	}
	return all[len(all)-1].Color
}
