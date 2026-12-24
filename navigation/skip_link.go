package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	skipBase = s.Of(center, s.Height(36), s.Margin(4), s.Padding(0, 12))
	skipLook = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
)

// SkipLinkOptions tune a SkipLink.
type SkipLinkOptions struct {
	// OnSkip runs as the user jumps to the target.
	OnSkip func()
}

// SkipLink opens while focused and moves focus to target.
func SkipLink(label string, target func() ui.Element, o SkipLinkOptions) ui.Element {
	if label == "" || target == nil {
		panic(fmt.Sprintf("navigation: SkipLink %q needs a label and a target", label))
	}
	// In flow: Tab reaches absolute elements last.
	bar, tall := ui.Box(), kit.Space(11)
	return bar.Children(func() {
		link := ui.ButtonBase().Label(label).BaseStyle(skipBase)
		k := follow(link.Focused, ui.Snappy)
		link.Style(skipLook, s.Radius(kit.Radius(1)), ui.LiveOpacity(func() float32 { return share(k) }))
		kit.OnClick(kit.Press(link), sound.Tap, func() {
			target().Focus()
			kit.Log("SkipLink", "jumped")
			if o.OnSkip != nil {
				o.OnSkip()
			}
		}).Children(func() { ui.Text(label).Style(single) })
		bar.Style(fill, s.Overflow(s.Clip), s.Height(func() float32 { return max(0, k.Get()*tall()) }))
	})
}
