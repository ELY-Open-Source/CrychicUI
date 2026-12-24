package feedback

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UndoToastOptions tune an UndoToast.
type UndoToastOptions struct {
	// Undo labels the button; "Undo" when empty.
	Undo string
	// Close names the close button; "Close" when empty.
	Close string
	// For is how long it shows; 5 s when zero.
	For time.Duration
}

var undoMotion = leaving(gone, s.X(40), s.Opacity(0))

// UndoToast is a toast with Undo and a countdown ring.
func UndoToast(message string, open *ui.Signal[bool], onUndo func(), o UndoToastOptions) ui.Element {
	if message == "" || open == nil || o.For < 0 {
		panic("feedback: UndoToast needs a message, open state and a positive For")
	}
	needed("UndoToast", message, "onUndo", onUndo)
	def(&o.Undo, "Undo")
	def(&o.Close, "Close")
	if o.For == 0 {
		o.For = 5 * time.Second
	}
	c := ui.Current()
	root := ui.Column().Style(s.Align(s.Start))
	end := func(event string, act func()) {
		open.Set(false)
		kit.Log("UndoToast", event)
		// First, so that OnChange can tell Undo from Close.
		act()
		root.SetChanged()
	}
	return root.Children(func() {
		ui.Show(open, func() {
			ends := c.Now().Add(o.For)
			ui.OnCleanup(c.After(o.For, func() { end("expired", func() {}) }))
			card := toastFace(ui.Box()).Style(s.Align(s.Center), undoMotion).Role(ui.RoleStatus).Label(message)
			kit.Arrive(card, kit.From{Y: 16, Fade: 1}, 0).Children(func() {
				ui.Box().BaseStyle(s.Size(20, 20)).Style(s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
					left := float32(max(ends.Sub(p.Now()), 0)) / float32(o.For)
					if left > 0 {
						p.AnimationFrame()
					}
					g := ringIn(r, r.W/10)
					g.arc(p, 0, 1, s.Palette.Border)
					g.arc(p, -90, left, s.Palette.Accent)
				})
				ui.Text(message).Style(s.Grow(1))
				button(o.Undo, false, func() { end("undone", onUndo) })
				closer(o.Close, func() { end("closed", func() {}) })
			})
		})
	})
}
