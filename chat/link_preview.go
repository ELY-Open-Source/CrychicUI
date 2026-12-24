package chat

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	previewBase = s.Of(s.Gap(2), s.Padding(8, 12))
	previewLook = s.Of(hugged, s.Overflow(s.Clip))
)

// LinkPreview is a title, host and image card; fades in.
func LinkPreview(title, host string, image func() *ui.Bitmap) ui.Element {
	if title == "" || host == "" {
		panic(fmt.Sprintf("chat: LinkPreview %q needs a title and a host", title))
	}
	root := kit.Card().Style(previewLook, s.Width(kit.Space(70))).Role(ui.RoleGroup).Label(title)
	return kit.Arrive(root, fadingIn, 0).Children(func() {
		if image != nil {
			ui.Show(func() bool { return image() != nil }, func() {
				ui.Box().Style(filled, s.AspectRatio(1.9)).Children(func() {
					ui.Image(func() ui.ImageSource { return image() }).Fit(ui.Cover).Style(filled, s.Height(s.Fill))
				})
			})
		}
		ui.Column().BaseStyle(previewBase).Style(filled).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(4)).Children(func() {
				glyph("link").Style(muted)
				note(host, 0.8).Style(oneLine)
			})
			ui.Text(title).Style(bold)
		})
	})
}
