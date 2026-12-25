package overlay

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// hoverGrace keeps the card while the pointer crosses the gap.
const hoverGrace = 300 * time.Millisecond

// HoverCard shows a card while anchor or card is hovered.
func HoverCard(label string, anchor ui.Element, content func()) ui.Element {
	if label == "" || content == nil {
		panic(fmt.Sprintf("overlay: HoverCard %q needs content", label))
	}
	nonNil("HoverCard", "anchor", anchor)
	// The card opens for focus, so the anchor takes it.
	anchor.Focusable()
	open := ui.NewSignal(false)
	moved(open.Get, "HoverCard")
	ui.PreviewCardBase(anchor, func(card ui.Element) {
		card.Label(label).BaseStyle(s.Width(288), s.Padding(16), s.Gap(8)).Style(popped, s.Radius(kit.Radius(1)))
		kit.Arrive(card, kit.From{Y: -4, Fade: 1}, 0)
		content()
	}, ui.PreviewCardOptions{Placement: below(8), Delay: -1, CloseDelay: hoverGrace, Open: open})
	return anchor
}
