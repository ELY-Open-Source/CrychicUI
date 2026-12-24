package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Service is one map node; Icon is optional.
type Service struct {
	Name, Icon string
	State      HealthState
}

// Call is traffic from one service to another.
type Call struct {
	From, To, Rate string
	Failing        bool
}

func (k Call) key() string { return strconv.Quote(k.From) + ">" + strconv.Quote(k.To) }

// ServiceMapOptions word the panel; States names Up to Down.
type ServiceMapOptions struct {
	Title, Hint string
	States      [3]string
}

// ServiceMap draws services by call depth; picks one; cue Select.
func ServiceMap[V ui.ListValue[Service], C ui.ListValue[Call]](services V, calls C, selected *ui.Signal[string], o ServiceMapOptions) ui.Element {
	def(&o.Title, "Service map")
	list, links, name := listed[Service](services), listed[Call](calls), func(v Service) string { return v.Name }
	now := checked(func() network {
		all := list()
		if len(all) == 0 || selected == nil {
			panic(fmt.Sprintf("devtools: ServiceMap %q needs services and a selection", o.Title))
		}
		return newNetwork(o.Title, all, links())
	})
	def(&o.Hint, "Pick a service to see its calls")
	for i, name := range [...]string{"Healthy", "Degraded", "Down"} {
		def(&o.States[i], name)
	}
	all := func() []Service { return now.Get().services }
	root := card(ui.RoleGroup)
	return root.Children(func() {
		kit.CardHead("radar", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(len(all())) }, s.Palette.Accent)
		})
		view := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), filled).Label(o.Title)
		c, size := ui.Current(), view.Size()
		at := ui.NewMemo(func() plan { return now.Get().plan(size.Get().Width, c.Theme().Space(1)) })
		view.Children(func() {
			canvas := ui.Box().Style(kept, s.Width(func() float32 { return at.Get().w }), s.Height(func() float32 { return at.Get().h })).
				Role(ui.RoleImage).Label(o.Title)
			drawCalls(canvas, now, at, selected)
			canvas.Children(func() {
				rows(all, name, func(k string, v func() Service) {
					spot := func() (x, y float32) { return at.Get().at(now.Get().spot(k)) }
					serviceNode(k, v, at.Get, spot, selected, ui.Untrack(place(all, name, k)), func() {
						if selected.Peek() == k {
							return
						}
						selected.Set(k)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("ServiceMap", "selected", "index", ui.Untrack(place(all, name, k)))
					})
				})
			})
		})
		serviceCalls(now.Get, selected, o)
	})
}

// drawCalls draws a curve per call and follows moves.
func drawCalls(canvas ui.Element, now *ui.Memo[network], at *ui.Memo[plan], selected *ui.Signal[string]) {
	draw := drawIn(700 * time.Millisecond)
	paints(canvas, 0, func() { now.Get(); at.Get(); selected.Get(); draw.Get() }, func(p *ui.Painter, r ui.Rect) {
		net, g := now.Peek(), at.Peek()
		for _, k := range net.calls {
			x0, y0 := g.at(net.spot(k.From))
			x1, y1 := g.at(net.spot(k.To))
			x0, y0, x1, y1 = r.X+x0+g.nodeW, r.Y+y0+g.nodeH/2, r.X+x1, r.Y+y1+g.nodeH/2
			ink, width := s.Palette.TextMuted.Alpha(0.35), g.unit/4
			if k.From == selected.Peek() || k.To == selected.Peek() {
				ink, width = s.Palette.Accent, g.unit/2
			}
			if k.Failing {
				ink = s.Palette.Danger
			}
			var edge ui.Path
			mid := (x0 + x1) / 2
			edge.MoveTo(x0, y0).CubeTo(mid, y0, mid, y1, x1, y1)
			p.StrokePath(edge.Trim(0, draw.Peek()), width, ink)
			if draw.Peek() >= 1 {
				p.FillPath(ring(x1, y1, g.unit*0.75), ink)
			}
		}
	})
}

// serviceNode is one pickable service box.
func serviceNode(name string, v func() Service, at func() plan, spot func() (x, y float32), selected *ui.Signal[string], i int, pick func()) {
	on := s.Background(s.Palette.Accent.Alpha(0.1))
	b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(6), s.Padding(0, 8)).Style(snappy, s.Position(s.Absolute),
		s.Left(func() float32 { x, _ := spot(); return x }), s.Top(func() float32 { _, y := spot(); return y }),
		s.Width(func() float32 { return at().nodeW }), s.Height(func() float32 { return at().nodeH }),
		s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Checked(on, s.BorderColor(s.Palette.Accent))))
	b.Label(name).Checked(func() bool { return selected.Get() == name }).OnClick(pick)
	kit.Arrive(b, kit.From{Scale: 0.9, Fade: 1}, time.Duration(max(0, i))*50*time.Millisecond).Children(func() {
		light(func() s.Color { return healthInk(v().State) }, 2)
		mark := func() string { return v().Icon }
		ui.DynamicOn(mark, func(mark string) {
			if mark != "" {
				glyph(mark, 14).Style(muted)
			}
		})
		ui.Text(name).Style(mono, rem(0.7), bold, restLine)
	})
}

// serviceCalls lists calls into and out of the pick.
func serviceCalls(now func() network, selected *ui.Signal[string], o ServiceMapOptions) {
	ui.Column().BaseStyle(s.Gap(4), s.Padding(10, 12)).Style(overRule).Children(func() {
		ui.DynamicOn(func() string {
			if _, ok := now().index[selected.Get()]; ok {
				return selected.Get()
			}
			return ""
		}, func(name string) {
			if name == "" {
				kit.Muted(o.Hint).Style(rem(0.75))
				return
			}
			state := func() HealthState { return now().services[now().index[name]].State }
			ui.Box().BaseStyle(across, s.Gap(8), s.Padding(0, 0, 4, 0)).Style(filled).Children(func() {
				ui.Text(name).Style(mono, rem(0.8), bold, restLine)
				kit.Chip(func() string { return o.States[state()] }, func() s.Color { return healthInk(state()) })
			})
			rows(func() (out []Call) {
				for _, k := range now().calls {
					if k.From == name || k.To == name {
						out = append(out, k)
					}
				}
				return out
			}, Call.key, func(_ string, k func() Call) { callRow(name, k) })
		})
	})
}

// callRow is one call as name sees it.
func callRow(name string, k func() Call) {
	ink := func() s.Color {
		if k().Failing {
			return s.Palette.Danger
		}
		return s.Palette.TextMuted
	}
	other, mark := ui.Untrack(k).To, "arrow-right"
	if other == name {
		other, mark = ui.Untrack(k).From, "arrow-left"
	}
	ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
		glyph(mark, 14).Style(s.TextColor(ink))
		ui.Text(other).Style(mono, rem(0.75), restLine)
		rate := func() string { return k().Rate }
		given(rate, func() { kit.Numeric(rate).Style(mono, rem(0.7), kept, s.TextColor(ink)) })
	})
}
