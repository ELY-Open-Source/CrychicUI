package chat

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// EditedMessageOptions tune an EditedMessage mark.
type EditedMessageOptions struct {
	Mark string
}

// EditedMessage is an "(edited)" mark whose tip shows the time.
func EditedMessage(at time.Time, o EditedMessageOptions) ui.Element {
	if at.IsZero() {
		panic("chat: EditedMessage needs a time")
	}
	def(&o.Mark, "(edited)")
	write := dates(i18n.DateOptions{Date: i18n.MediumStyle, Time: i18n.ShortStyle})
	root := note(o.Mark, 0.75).Style(italic, hugged).Tooltip(func() string { return write(at) })
	return kit.Arrive(root, fadingIn, 0)
}
