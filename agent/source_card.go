package agent

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SourceCardOptions tune a SourceCard.
type SourceCardOptions struct {
	// OnOpen runs once the user opened the source.
	OnOpen func()
}

var (
	sourceBase = s.Of(s.Align(s.Stretch), s.Gap(6), s.Padding(12))
	sourceLook = s.Of(quiet, filled, s.MinWidth(0), s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.06)}))
)

// SourceCard shows a title, host and snippet; lifts on hover.
func SourceCard(n int, src Source, o SourceCardOptions) ui.Element {
	if n < 1 {
		panic(fmt.Sprintf("agent: SourceCard %d needs a number from 1", n))
	}
	validSource("SourceCard", src)
	visit := opener(src)
	root := kit.Press(ui.ButtonBase().BaseStyle(sourceBase).Style(sourceLook, rounded()).Role(ui.RoleLink).Label(src.Title))
	kit.OnClick(kit.Lift(root), sound.Tap, func() {
		visit()
		kit.Log("SourceCard", "opened", "index", n)
		if o.OnOpen != nil {
			o.OnOpen()
		}
	})
	return root.Children(func() {
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			hostTile(src.Host)
			note(src.Host, 0.8).Style(restLine)
			kit.Numeric(strconv.Itoa(n)).BaseStyle(countBase).Style(countLook, rem(0.7))
		})
		ui.Text(src.Title).Style(bold)
		if src.Snippet != "" {
			note(src.Snippet, 0.85)
		}
		ui.Row().BaseStyle(across, s.Gap(4)).Style(filled, accent).Children(func() {
			glyph("external-link")
			ui.Text(src.URL).Style(rem(0.75), restLine)
		})
	})
}
