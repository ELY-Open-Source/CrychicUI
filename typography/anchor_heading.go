package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnchorHeadingOptions tune an AnchorHeading.
type AnchorHeadingOptions struct {
	// OnCopy runs once the user copied the anchor.
	OnCopy func()
}

var (
	anchorBase = s.Of(row, s.Gap(8))
	anchorLook = s.Of(accent, s.Opacity(0), s.GroupHover(s.Opacity(1)), s.FocusVisible(s.Opacity(1)))
)

// AnchorHeading adds a hover anchor that copies its fragment.
func AnchorHeading[V ui.StringValue](text V, anchor string, o AnchorHeadingOptions) ui.Element {
	need("AnchorHeading", "", "text", text)
	if anchor == "" {
		panic("typography: AnchorHeading needs an anchor")
	}
	c := ui.Current()
	return ui.Row().BaseStyle(anchorBase).Style(hugged).Group().Children(func() {
		Heading(text, 2)
		hash := kit.Press(ui.ButtonBase().Label("Copy anchor").Style(anchorLook))
		kit.OnClick(hash, sound.Pop, func() {
			c.WriteClipboard("#" + anchor)
			if o.OnCopy != nil {
				o.OnCopy()
			}
		}).Children(func() { ui.Text("#") })
	})
}
