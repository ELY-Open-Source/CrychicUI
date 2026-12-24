package agent

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CitationOptions tune a Citation.
type CitationOptions struct {
	// OnOpen runs once the user opened the source.
	OnOpen func()
}

var (
	citeBase = s.Of(across, s.Justify(s.Center), s.MinWidth(20), s.Padding(1, 5))
	citeLook = s.Of(kept, pill, s.AlignSelf(s.Center), tinted, accent, s.Hover(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
)

// Citation is a numbered chip opening a source.
func Citation(n int, src Source, o CitationOptions) ui.Element {
	if n < 1 {
		panic(fmt.Sprintf("agent: Citation %d needs a number from 1", n))
	}
	validSource("Citation", src)
	visit, name := opener(src), strconv.Itoa(n)
	root := kit.Press(ui.ButtonBase().BaseStyle(citeBase).Style(citeLook).Label(name + " " + src.Title).Tooltip(src.Title + " · " + src.Host))
	kit.OnClick(kit.Lift(root), sound.Open, func() {
		visit()
		kit.Log("Citation", "opened", "index", n)
		if o.OnOpen != nil {
			o.OnOpen()
		}
	})
	return root.Children(func() { ui.Text(name).Style(rem(0.7), bold, kept) })
}
