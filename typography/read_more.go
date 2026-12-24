package typography

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReadMoreOptions tune a ReadMore.
type ReadMoreOptions struct {
	// Label names the expand action, read once.
	Label string
}

// moreLook is kit.Press with a timed exit.
var moreLook = s.Of(hugged, accent, s.Pressed(s.Scale(0.97)), s.Exit(s.Opacity(0)),
	ui.Animate(&ui.Transition{Animation: ui.Snappy, ExitDuration: 200 * time.Millisecond, ExitEase: ui.EaseOut}))

// ReadMore fades a clamped tail and expands on click.
func ReadMore[V ui.StringValue](text V, lines int, open *ui.Signal[bool], o ReadMoreOptions) ui.Element {
	need("ReadMore", "", "text", text)
	if lines <= 0 || open == nil {
		panic("typography: ReadMore needs lines and open state")
	}
	if o.Label == "" {
		o.Label = "Read more"
	}
	root := ui.Column().BaseStyle(s.Gap(8)).Style(springy)
	return root.Children(func() {
		// It shrinks as the root grows, so the button glides.
		ui.Box().Style(filled, s.MinHeight(0)).Children(func() {
			body := ui.Box().Style(filled, s.NoShrink(true))
			body.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if !open.Peek() {
					h := min(p.Theme().Rem(2), r.H)
					back := s.Palette.Background
					g := ui.LinearGradient{From: back.Alpha(0), To: back, Angle: 180}
					p.FillGradient(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, g, 0)
				}
			})
			ui.Effect(func() {
				open.Get()
				body.Repaint()
			})
			body.Children(func() { clamped(text, lines, open) })
		})
		ui.Show(func() bool { return !open.Get() }, func() {
			more := ui.ButtonBase().BaseStyle(toggleBase).Style(moreLook)
			kit.OnClick(more, sound.Tap, func() {
				open.Set(true)
				root.SetChanged()
				kit.Log("ReadMore", "expanded")
			}).Children(func() { ui.Text(o.Label) })
		})
	})
}
