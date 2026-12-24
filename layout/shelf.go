package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShelfOptions tune a Shelf.
type ShelfOptions struct {
	// Action labels the link; "See all" when empty.
	Action string
	// OnAction runs as the link is clicked.
	OnAction func()
}

var (
	shelfLink  = s.Of(s.TextColor(s.Palette.Accent), s.Hover(s.TextColor(s.Palette.AccentHover)))
	shelfNudge = s.Of(iconSize, ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}), s.GroupHover(s.X(2)))
)

// Shelf is a titled sideways row with a see-all link.
func Shelf[V ui.StringValue](title V, o ShelfOptions, content func()) ui.Element {
	need("Shelf", "title", title)
	need(titled("Shelf", title), "content", content)
	if o.Action == "" {
		o.Action = "See all"
	}
	return ui.Column().BaseStyle(s.Gap(8)).Style(s.Width(s.Fill)).Children(func() {
		ui.Box().BaseStyle(rowed, s.Gap(8)).Style(s.Width(s.Fill)).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold), s.Grow(1))
			link := ui.ButtonBase().BaseStyle(rowed, s.Justify(s.Center), s.NoShrink(true), s.Gap(4), s.Padding(4)).
				Style(shelfLink, s.Radius(kit.Radius(1))).Group()
			kit.OnClick(kit.Press(link), sound.Tap, func() {
				kit.Log("Shelf", "see all")
				if o.OnAction != nil {
					o.OnAction()
				}
			}).Children(func() {
				ui.Text(o.Action)
				ui.Icon(icon.Must("chevron-right")).Style(shelfNudge)
			})
		})
		ui.ScrollView().Style(sideways, s.Width(s.Fill)).Focusable().Label(title).Children(func() {
			ui.Box().BaseStyle(rowed, s.Gap(12), s.Padding(4, 0)).Children(content)
		})
	})
}
