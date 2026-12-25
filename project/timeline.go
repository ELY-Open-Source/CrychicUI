package project

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimelineTask is one Gantt interval as span fractions.
type TimelineTask struct {
	ID, Title  string
	Start, End float64
}

// TimelineOptions head the span with evenly spaced Ticks.
type TimelineOptions struct{ Ticks []string }

var spanInks = [...]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}

// Timeline shows Gantt bars; drag or arrows resize; cue Tick.
func Timeline(tasks *ui.Signal[[]TimelineTask], o TimelineOptions) ui.Element {
	const bad = "project: Timeline needs tasks"
	if tasks == nil {
		panic(bad)
	}
	id := func(task TimelineTask) string { return task.ID }
	now := ui.NewMemoFunc(func() []TimelineTask {
		all := tasks.Get()
		if len(all) == 0 {
			panic(bad)
		}
		names := make([]string, len(all))
		for i, task := range all {
			if task.Start < 0 || task.End <= task.Start || task.End > 1 || !finite(task.Start) || !finite(task.End) {
				panic(fmt.Sprintf("project: Timeline task %q has an invalid span", task.Title))
			}
			names[i] = task.Title
		}
		unique("Timeline", names)
		kit.Unique(all, id, "project: Timeline")
		return all
	}, nil)
	place := func(all []TimelineTask, k string) int {
		return slices.IndexFunc(all, func(task TimelineTask) bool { return task.ID == k })
	}
	root := ui.Column().BaseStyle(s.Gap(6)).Style(filled).Role(ui.RoleGroup)
	// resize moves the end by a share; false if unmoved.
	resize := func(k string, by float64) bool {
		all := slices.Clone(tasks.Peek())
		i := place(all, k)
		if i < 0 {
			return false
		}
		cur := all[i]
		next := min(1, max(cur.Start+min(0.05, cur.End-cur.Start), cur.End+by))
		if next == cur.End {
			return false
		}
		all[i].End = next
		tasks.Set(all)
		root.SetChanged()
		return true
	}
	return root.Children(func() {
		if len(o.Ticks) > 0 {
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(8)).Style(filled).Children(func() {
				ui.Box().BaseStyle(s.Width(96)).Style(kept)
				ui.Box().BaseStyle(s.Direction(s.Horizontal)).Style(flexible).Children(func() {
					for _, tick := range o.Ticks {
						ui.Box().Style(flexible, s.Basis(0)).Children(func() {
							kit.Muted(tick).Style(rem(0.65), bold, s.SingleLine(true), s.MinWidth(0))
						})
					}
				})
			})
		}
		arrive := kit.Stagger()
		rows(now.Get, id, func(k string, task func() TimelineTask) {
			arrive(ui.Box().BaseStyle(across, s.Gap(8)).Style(filled)).Children(func() {
				ui.Text(func() string { return task().Title }).BaseStyle(s.Width(96)).Style(rem(0.8), kept, s.SingleLine(true))
				timelineTrack(task, func() s.Color {
					return spanInks[max(0, place(now.Get(), k))%len(spanInks)]
				}, len(o.Ticks), func(by float64) bool { return resize(k, by) })
			})
		})
	})
}

// timelineTrack draws a span whose end a drag moves.
func timelineTrack(task func() TimelineTask, ink func() s.Color, ticks int, resize func(by float64) bool) {
	c, held := ui.Current(), ui.NewSignal(false)
	track := ui.Box().Focusable().Role(ui.RoleSlider).Label(func() string { return task().Title }).
		Range(0, 100, func() float64 { return 100 * task().End }).BaseStyle(s.Height(28)).Style(flexible, s.Radius(kit.Radius(1)), s.Overflow(s.Clip), eased,
		s.Cursor(s.CursorResizeEW), s.Background(s.Palette.SurfaceHover.Alpha(0.5)), s.Hover(s.Background(s.Palette.SurfaceHover)))
	fill := ui.AnimateColorTo(func() s.Color {
		if held.Get() {
			return ink()
		}
		return ink().Alpha(0.7)
	}, ui.Snappy)
	lo := ui.AnimateTo(func() float32 { return float32(task().Start) }, ui.Snappy)
	hi := ui.AnimateTo(func() float32 { return float32(task().End) }, ui.Snappy)
	ui.Effect(func() {
		fill.Get()
		lo.Get()
		hi.Get()
		track.Repaint()
	})
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		u := r.H / 7
		p.Clip(r, min(c.Theme().Radius, r.W/2, r.H/2), func() {
			for k := 1; k < ticks; k++ {
				x := r.X + r.W*float32(k)/float32(ticks)
				p.Line(x, r.Y, x, r.Y+r.H, 1, s.Palette.Border.Alpha(0.7))
			}
			bar := ui.Rect{X: r.X + r.W*lo.Peek(), Y: r.Y + u, W: r.W * (hi.Peek() - lo.Peek()), H: r.H - 2*u}
			p.Fill(bar, fill.Peek(), u)
			grip := u / 2
			p.Fill(ui.Rect{X: bar.X + bar.W - 3*grip, Y: bar.Y + bar.H/4, W: grip, H: bar.H / 2}, s.Palette.AccentText.Alpha(0.8), grip/2)
		})
	})
	resized := func() {
		sound.Play(sound.Tick)
		kit.Log("Timeline", "resized", "id", task().ID)
	}
	step := func(by float64) func() {
		return func() {
			if resize(by) {
				resized()
			}
		}
	}
	track.OnShortcut(0, ui.KeyLeft, step(-0.05)).OnShortcut(0, ui.KeyRight, step(0.05))
	at, moved := float32(0), false
	track.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				held.Set(true)
				at, moved = ev.Window.X, false
			}
		case ui.PointerMove:
			if width := track.LayoutBounds().W; held.Peek() && width > 0 {
				moved = resize(float64((ev.Window.X-at)/width)) || moved
				at = ev.Window.X
			}
		case ui.PointerRelease, ui.PointerCancel:
			if held.Peek() && moved {
				resized()
			}
			held.Set(false)
		}
	})
}
