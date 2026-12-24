package project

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

// Branch is one node around a mind map's center.
type Branch struct{ ID, Name string }

// MindMapOptions word the add button.
type MindMapOptions struct{ Add string }

// mapRoom places nodes on a canvas; u is one space.
type mapRoom struct{ w, h, u float32 }

// node is the widest a side node may be.
func (m mapRoom) node() float32 { return min(24*m.u, max(0, m.w/2-13*m.u-2*m.u-3*m.u)) }

// at is the middle of node k of n.
func (m mapRoom) at(k, n int) (x, y float32) {
	a := -math.Pi/2 + 2*math.Pi*float64(k)/float64(n)
	rx, ry := m.w/2-m.node()/2-3*m.u, m.h/2-4.5*m.u-3*m.u
	return m.w/2 + rx*float32(math.Cos(a)), m.h/2 + ry*float32(math.Sin(a))
}

// MindMap asks for a branch at added; cue Pop.
func MindMap[V ui.ListValue[Branch]](center string, branches V, added *ui.Signal[int], o MindMapOptions) ui.Element {
	bad := fmt.Sprintf("project: MindMap %q needs state and at most 8 branches", center)
	read := kit.List[Branch](branches)
	if center == "" || added == nil || read == nil {
		panic(bad)
	}
	id := func(b Branch) string { return b.ID }
	now := ui.NewMemoFunc(func() []Branch {
		all, at := read(), added.Get()
		if at < -1 || at > len(all) || len(all) > 8 {
			panic(bad)
		}
		names := make([]string, len(all))
		for i, b := range all {
			names[i] = b.Name
		}
		unique("MindMap", names)
		kit.Unique(all, id, fmt.Sprintf("project: MindMap %q", center))
		return all
	}, nil)
	place := func(all []Branch, k string) int {
		return slices.IndexFunc(all, func(b Branch) bool { return b.ID == k })
	}
	def(&o.Add, "Add branch")
	c, root := ui.Current(), card()
	return root.Children(func() {
		canvas := ui.Box().BaseStyle(s.Height(320)).Style(filled)
		room := func() mapRoom {
			size := canvas.Size().Get()
			return mapRoom{size.Width, size.Height, c.Theme().Space(1)}
		}
		grown := map[string]*ui.Animated{}
		ui.Effect(func() {
			now.Get()
			canvas.Repaint()
		})
		canvas.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			m, all := mapRoom{r.W, r.H, r.H / 80}, now.Peek()
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			for k, b := range all {
				x, y := m.at(k, len(all))
				var path ui.Path
				mx := cx + (r.X+x-cx)/2
				path.MoveTo(cx, cy).CubeTo(mx, cy, mx, r.Y+y, r.X+x, r.Y+y)
				p.StrokePath(path.Trim(0, grown[b.ID].Peek()), 1.5, labelInk(b.Name).Alpha(0.55))
			}
		}))
		canvas.Children(func() {
			ui.Box().BaseStyle(centered, s.Width(104), s.Height(44), s.Padding(0, 12)).Style(s.Position(s.Absolute),
				s.Left(func() float32 { m := room(); return m.w/2 - 13*m.u }), s.Top(func() float32 { m := room(); return m.h/2 - 5.5*m.u }),
				s.Radius(999), s.Background(s.Palette.Accent), s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: kit.Shade(0.12)})).Label(center).Children(func() {
				ui.Text(center).Style(rem(0.85), bold, s.TextColor(s.Palette.AccentText), s.MinWidth(0), s.SingleLine(true))
			})
			rows(now.Get, id, func(k string, branch func() Branch) {
				delay := time.Duration(place(now.Peek(), k)) * 50 * time.Millisecond
				grow := ui.Keyframes([]ui.Keyframe{{}, {At: 400 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{Delay: delay})
				grown[k] = grow
				ui.OnCleanup(func() { delete(grown, k) })
				ui.Effect(func() {
					grow.Get()
					canvas.Repaint()
				})
				name := func() string { return branch().Name }
				ink := func() s.Color { return labelInk(name()) }
				last := 0
				spot := func() (m mapRoom, x, y float32) {
					all := now.Get()
					if i := place(all, k); i >= 0 {
						last = i
					}
					m = room()
					x, y = m.at(last, max(1, len(all)))
					return m, x, y
				}
				node := ui.Box().BaseStyle(centered, s.Height(36), s.Padding(0, 8)).Style(s.Position(s.Absolute),
					s.Left(func() float32 { m, x, _ := spot(); return x - m.node()/2 }), s.Top(func() float32 { m, _, y := spot(); return y - 4.5*m.u }),
					s.Width(func() float32 { return room().node() }), s.Radius(999), s.Background(tinted(ink, 0.14)), s.BorderWidth(1),
					s.BorderColor(func() s.Color { return ink().Alpha(0.45) })).Label(name)
				kit.Arrive(node, kit.From{Scale: 0.5, Fade: 1}, delay).Children(func() {
					ui.Text(name).Style(rem(0.75), bold, s.TextColor(ink), s.MinWidth(0), s.SingleLine(true))
				})
			})
		})
		ui.Box().BaseStyle(across, s.Padding(8, 10)).Style(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(6), s.Padding(6, 10)).Style(muted, s.Radius(999), s.Background(s.Palette.Background),
				s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Accent)))).
				Label(o.Add).Disabled(func() bool { return len(now.Get()) == 8 }).OnClick(func() {
				// Every click asks, also at the same place again.
				n := len(now.Get())
				added.Set(n)
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("MindMap", "added", "count", n+1)
			}).Children(func() {
				glyph("plus", 14)
				ui.Text(o.Add).Style(rem(0.78), kept)
			})
		})
	})
}
