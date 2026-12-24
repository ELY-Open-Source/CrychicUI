package learn

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Lesson is one stop on a path; done lessons lead.
type Lesson struct {
	ID, Title, Icon string
	Minutes         int
	Done            bool
}

// LessonPathOptions word the path; Meta takes number and minutes.
type LessonPathOptions struct{ Meta, Locked string }

// A stop is 17 spaces high, its button 12 wide.
const (
	stopUnits = 17
	nodeUnits = 12
)

var (
	nodeBase = s.Of(centered, s.Size(4*nodeUnits))
	nodeLook = s.Of(kept, round, s.Position(s.Absolute), s.Background(s.Palette.SurfaceHover), muted,
		s.BorderColor(s.Palette.Background))
	layerLook = s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), filled, s.Height(s.Fill))
)

// opened is the first lesson not done, else their count.
func opened(lessons []Lesson) int {
	for i, l := range lessons {
		if !l.Done {
			return i
		}
	}
	return len(lessons)
}

// checkLessons panics on a path that cannot be drawn.
func checkLessons(all []Lesson) {
	for i, l := range all {
		if l.Icon == "" || l.Minutes < 0 {
			panic(fmt.Sprintf("learn: LessonPath lesson %q needs an icon and minutes of at least 0", l.Title))
		}
		if l.Done && opened(all) < i {
			panic(fmt.Sprintf("learn: LessonPath lesson %q is done after an open one", l.Title))
		}
	}
	unique("LessonPath", column(all, func(l Lesson) string { return l.Title }))
	unique("LessonPath", column(all, func(l Lesson) string { return l.ID }))
}

// bend is the center of stop i on the canvas.
func bend(i int, w, unit float32) (x, y float32) {
	side := [4]float32{0, 1, 0, -1}[i%4]
	return w/2 + sway(w, unit)*side, unit * (2 + stopUnits*float32(i) + stopUnits/2.0)
}

func sway(w, unit float32) float32 { return min(w*0.22, 18*unit) }

// LessonPath winds lessons down a path; cue Select.
func LessonPath[V ui.ListValue[Lesson]](lessons V, picked *ui.Signal[string], o LessonPathOptions) ui.Element {
	const bad = "learn: LessonPath needs lessons and a pick in range"
	read := kit.List[Lesson](lessons)
	if picked == nil || read == nil {
		panic(bad)
	}
	path := listed("learn: LessonPath", read, func(l Lesson) string { return l.ID }, func(all []Lesson) {
		if len(all) == 0 {
			panic(bad)
		}
		checkLessons(all)
	})
	ui.Effect(func() {
		if picked.Get() != "" && path.index(picked.Get()) < 0 {
			panic(bad)
		}
	})
	def(&o.Meta, "Lesson %d · %d min")
	def(&o.Locked, "%s, locked")
	root := card().Role(ui.RoleList)
	pick := func(id string) {
		if picked.Peek() == id || path.index(id) > opened(path.all.Get()) {
			return
		}
		picked.Set(id)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("LessonPath", "picked", "lesson", path.index(id))
	}
	return root.Children(func() {
		unit := kit.Space(1)
		canvas := ui.Box().Style(filled, s.Position(s.Relative), s.Height(func() float32 {
			return unit() * (stopUnits*float32(len(path.all.Get())) + 4)
		}))
		drawTrail(canvas, path)
		size := canvas.Size()
		canvas.Children(func() {
			ui.Show(func() bool { return opened(path.all.Get()) < len(path.all.Get()) }, func() { pulse(path) })
			path.each(func(id string, lesson func() Lesson, at func() int) {
				spot := func() (x, y float32) { return bend(at(), size.Get().Width, unit()) }
				open := func() bool { return at() <= opened(path.all.Get()) }
				now := func() bool { return at() == opened(path.all.Get()) }
				stopNode(lesson, spot, open, now, func() bool { return picked.Get() == id }, o.Locked,
					time.Duration(ui.Untrack(at))*90*time.Millisecond, func() { pick(id) })
				room := func() float32 {
					w, u := size.Get().Width, unit()
					return max(10*u, w/2-sway(w, u)/2-(nodeUnits/2+6)*u)
				}
				stopWords(lesson, spot, room, func() bool { return at()%4 != 1 }, open,
					func() string { return fmt.Sprintf(o.Meta, at()+1, lesson().Minutes) })
			})
		})
	})
}

// stopNode is a lesson's round button on the path.
func stopNode(lesson func() Lesson, spot func() (x, y float32), open, now, on func() bool, locked string, delay time.Duration, pick func()) {
	unit := kit.Space(1)
	lit := func() bool { return lesson().Done || now() }
	b := kit.Press(ui.ButtonBase().BaseStyle(nodeBase).Style(nodeLook, s.BorderWidth(kit.Space(0.75)),
		s.Left(func() float32 { x, _ := spot(); return x - nodeUnits/2*unit() }),
		s.Top(func() float32 { _, y := spot(); return y - nodeUnits/2*unit() }),
		s.Checked(s.BorderColor(s.Palette.Text)),
		s.When(now, s.Background(s.Palette.Accent)),
		s.When(func() bool { return lesson().Done }, s.Background(s.Palette.Success)),
		s.When(lit, s.TextColor(s.Palette.AccentText)))).
		Label(func() string {
			if open() {
				return lesson().Title
			}
			return fmt.Sprintf(locked, lesson().Title)
		}).Checked(on).Disabled(func() bool { return !open() }).OnClick(pick)
	kit.Arrive(b, kit.From{Scale: 0.5, Fade: 1}, delay).Children(func() {
		glyph(func() string {
			switch {
			case lesson().Done:
				return "check"
			case !open():
				return "lock"
			}
			return lesson().Icon
		}, 22)
	})
}

// stopWords sit beside a stop, on its roomier side.
func stopWords(lesson func() Lesson, spot func() (x, y float32), room func() float32, right, open func() bool, meta func() string) {
	unit := kit.Space(1)
	left := func() float32 {
		x, _ := spot()
		if right() {
			return x + (nodeUnits/2+3)*unit()
		}
		return x - (nodeUnits/2+3)*unit() - room()
	}
	ui.Column().BaseStyle(s.Gap(2)).Style(s.Position(s.Absolute), s.Left(left), s.Width(room),
		s.Top(func() float32 { _, y := spot(); return y - 4.5*unit() }),
		s.When(func() bool { return !right() }, s.Align(s.End))).Children(func() {
		ui.Text(func() string { return lesson().Title }).Style(rem(0.8), bold, s.MaxWidth(room), s.SingleLine(true),
			s.When(func() bool { return !open() }, muted))
		kit.Muted(meta).Style(rem(0.68), s.MaxWidth(room), s.SingleLine(true))
	})
}

// canvasUnit is one space of a path of n stops.
func canvasUnit(r ui.Rect, n int) float32 { return r.H / float32(stopUnits*n+4) }

// drawTrail draws the path between stops, once from its start.
func drawTrail(canvas ui.Element, path roster[Lesson]) {
	trim := drawIn(900*time.Millisecond, 0)
	repaint(canvas, func() { trim.Get(); path.all.Get() })
	canvas.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		all := path.all.Peek()
		unit, now := canvasUnit(r, len(all)), opened(all)
		for i := 1; i < len(all); i++ {
			x0, y0 := bend(i-1, r.W, unit)
			x1, y1 := bend(i, r.W, unit)
			var seg ui.Path
			mid := (y0 + y1) / 2
			seg.MoveTo(r.X+x0, r.Y+y0).CubeTo(r.X+x0, r.Y+mid, r.X+x1, r.Y+mid, r.X+x1, r.Y+y1)
			ink := s.Palette.Border
			if all[i].Done || i == now {
				ink = s.Palette.Accent.Alpha(0.6)
			}
			if span := trim.Peek()*float32(len(all)-1) - float32(i-1); span > 0 {
				p.StrokePath(seg.Trim(0, min(1, span)), unit, ink)
			}
		}
	}))
}

// pulse rings the current stop, below its button.
func pulse(path roster[Lesson]) {
	beat := ui.Loop(1400*time.Millisecond, ui.EaseOut)
	layer := ui.Box().Style(layerLook)
	repaint(layer, func() { beat.Get(); path.all.Get() })
	layer.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		all := path.all.Peek()
		unit, now := canvasUnit(r, len(all)), opened(all)
		if now == len(all) {
			return
		}
		x, y := bend(now, r.W, unit)
		p.FillPath(ring(r.X+x, r.Y+y, unit*(nodeUnits/2+3*beat.Peek())), s.Palette.Accent.Alpha(0.25*(1-beat.Peek())))
	}))
}
