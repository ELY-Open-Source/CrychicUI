package overlay

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PopoverCard is an arrowed card scaling from its anchor.
func PopoverCard(anchor ui.Element, open *ui.Signal[bool], content func()) ui.Element {
	if open == nil || content == nil {
		panic("overlay: PopoverCard needs open and content")
	}
	nonNil("PopoverCard", "anchor", anchor)
	moved(open.Get, "PopoverCard", sound.Open)
	ui.PopoverBase(anchor, bound(open, func() { anchor.SetChanged() }), func(panel ui.Element) {
		kit.Arrive(panel.BaseStyle(s.Align(s.Center)).Style(s.Origin(0.5, 0), s.Radius(kit.Radius(1))), kit.From{Scale: 0.9, Fade: 1}, 0)
		ui.Box().BaseStyle(s.Size(12, 12), s.Margin(0, 0, -6, 0)).Style(paper, edged, s.Rotate(45))
		card := ui.Column().BaseStyle(s.Width(288), s.Padding(16), s.Gap(8)).Style(popped, s.Radius(kit.Radius(1)))
		card.Children(content)
		enter(panel)
		// Focusable first: else the name goes to a control inside.
		panel.LabelledBy(card)
	}, below(10))
	return anchor
}
