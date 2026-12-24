package schedule

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DragCreateOptions are the drag-create labels.
type DragCreateOptions struct{ Label string }

var (
	createBase = s.Of(across, s.Height(96), s.Gap(8))
	ghostBase  = s.Padding(4, 8)
	ghostLook  = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.16)), s.TextColor(s.Palette.Accent))
)

// DragCreate drags over hours to create an event; cue Pop.
func DragCreate(start, end *ui.Signal[time.Time], created *ui.Signal[bool], o DragCreateOptions) ui.Element {
	if start == nil || end == nil || created == nil {
		panic("schedule: DragCreate needs start and state")
	}
	from := ui.NewMemo(func() time.Time {
		if start.Get().IsZero() {
			panic("schedule: DragCreate needs start and state")
		}
		return start.Get()
	})
	def(&o.Label, "Drag to create")
	hourH, held := kit.Space(12), ui.NewSignal(false)
	root := ui.Box().BaseStyle(createBase).Style(filled, s.Cursor(s.CursorGrab)).Role(ui.RoleGroup).Label(o.Label)
	visualY, moved := float32(0), false
	dragged(root, func(dy float32) {
		held.Set(true)
		if dy == 0 {
			return
		}
		visualY += dy
		moved = true
		end.Set(start.Peek().Add(time.Duration(visualY/hourH()) * time.Hour))
	}, func() {
		held.Set(false)
		visualY = 0
		if !moved {
			return
		}
		moved = false
		if end.Peek().After(start.Peek()) {
			created.Set(true)
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("DragCreate", "created", "minutes", int(end.Peek().Sub(start.Peek()).Minutes()))
		}
	})
	return root.Children(func() {
		ui.Column().BaseStyle(s.Width(44)).Style(kept).Children(func() {
			for h := range 2 {
				ui.Box().BaseStyle(s.Height(48)).Children(func() {
					kit.Muted(func() string { return from.Get().Add(time.Duration(h) * time.Hour).Format("15:04") }).Style(rem(0.65))
				})
			}
		})
		grow := ui.AnimateTo(func() float32 {
			return max(0, min(float32(end.Get().Sub(from.Get()).Hours()), 2)) * hourH()
		}, ui.Snappy)
		area := ui.Box().Style(flexible, eased, s.Height(s.Fill), s.Radius(kit.Radius(1)), s.Overflow(s.Clip),
			s.Background(pick(held.Get, s.Palette.Accent.Alpha(0.08), s.Palette.SurfaceHover.Alpha(0.4))))
		area.Draw(func(p *ui.Painter, r ui.Rect) { p.Line(r.X, r.Y+r.H/2, r.X+r.W, r.Y+r.H/2, 1, s.Palette.Border) })
		area.Children(func() {
			ui.Show(func() bool { return grow.Get() < 1 }, func() {
				ui.Box().BaseStyle(across, s.Justify(s.Center), s.Gap(6)).Style(overlaid, s.Insets(0), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("mouse-pointer-2", 14)
					ui.Text(o.Label).Style(rem(0.75))
				})
			}, func() {
				ui.Column().BaseStyle(ghostBase).Style(ghostLook, overlaid, s.Left(kit.Space(1)), s.Right(kit.Space(1)), s.Top(0),
					s.Height(grow.Get), s.Radius(kit.Space(1))).Children(func() {
					kit.Numeric(func() string { return from.Get().Format("15:04") + "–" + end.Get().Format("15:04") }).Style(rem(0.7), bold)
				})
			})
		})
	})
}
