package marketing

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Platform is one download target.
type Platform struct{ ID, Name, Icon, Note, URL string }

// DownloadOptions word it; Get takes a platform.
type DownloadOptions struct {
	// Title follows; nil or empty shows none.
	Title     func() string
	Text, Get string
	// Opened receives the last opened URL.
	Opened *ui.Signal[string]
}

var tileBase = s.Of(s.Direction(s.Vertical), s.Align(s.Stretch), s.Gap(8), s.Padding(16))

// Download offers the app per platform; cue Tap.
func Download(platforms []Platform, o DownloadOptions) ui.Element {
	def(&o.Get, "Download for %s")
	title := orZero(o.Title)
	label := ui.Untrack(title)
	if len(platforms) == 0 {
		panic(fmt.Sprintf("marketing: Download %q needs platforms", label))
	}
	for _, p := range platforms {
		if blank(p.Icon) || blank(p.URL) {
			panic(fmt.Sprintf("marketing: Download %q platform %q needs an icon and a URL", label, p.Name))
		}
	}
	distinct("Download", label, platforms, func(p Platform) string { return p.Name }, func(p Platform) string { return p.ID })
	c := ui.Current()
	root := section(16)
	return root.Children(func() {
		heading(title, o.Text)
		ui.Box().BaseStyle(wrapping, s.Gap(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			for i, p := range platforms {
				b := kit.Press(ui.ButtonBase().BaseStyle(tileBase).Style(flexible, s.Basis(kit.Space(52)), s.Radius(kit.Radius(1.5)),
					choiceLook(always(false))).Label(fmt.Sprintf(o.Get, p.Name)).Group())
				kit.OnClick(b, sound.Tap, func() {
					c.OpenURL(p.URL)
					if o.Opened != nil {
						o.Opened.Set(p.URL)
					}
					root.SetChanged()
					kit.Log("Download", "opened", "index", i)
				})
				arrive(b).Children(func() {
					ui.Box().BaseStyle(apart).Style(filled).Children(func() {
						tile(p.Icon, s.Palette.Accent, 10)
						glyph("download", 18).Style(muted, snappy, s.GroupHover(accented, s.Y(3)))
					})
					say(p.Name, 0.92, bold, fullLine)
					if p.Note != "" {
						mute(p.Note, 0.74, fullLine)
					}
				})
			}
		})
	})
}
