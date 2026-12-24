package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BannerOptions tune a Banner.
type BannerOptions struct {
	// Tone colors the bar; ToneInfo when zero.
	Tone Tone
	// Close names the close button; "Dismiss" when empty.
	Close string
}

var bannerBase = s.Of(across, s.Gap(12), s.Padding(8, 16))

// Banner is a full-width bar that slides down.
func Banner(message, action string, onAction func(), open *ui.Signal[bool], o BannerOptions) ui.Element {
	if message == "" || open == nil {
		panic("feedback: Banner needs a message and open state")
	}
	if action != "" {
		needed("Banner", message, "onAction", onAction)
	}
	def(&o.Close, "Dismiss")
	col, mark := look(o.Tone)
	root := ui.Column().Style(filled, s.Overflow(s.ClipY))
	return root.Children(func() {
		ui.Show(open, func() {
			bar := ui.Box().BaseStyle(bannerBase).Style(filled, collapse, s.Background(col.Alpha(0.12)),
				s.BorderWidth(0, 0, 1, 0), s.BorderColor(col.Alpha(0.3))).Role(ui.RoleStatus).Label(message)
			kit.Arrive(bar, kit.From{Y: -48}, 0).Children(func() {
				glyph(mark).Style(s.TextColor(col))
				ui.Text(message).Style(s.Grow(1))
				if action != "" {
					button(action, true, func() {
						kit.Log("Banner", "action")
						onAction()
					})
				}
				closer(o.Close, func() {
					open.Set(false)
					kit.Log("Banner", "closed")
					root.SetChanged()
				})
			})
		})
	})
}
