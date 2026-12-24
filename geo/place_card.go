package geo

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Place is a spot; zero Rating hides the stars.
type Place struct {
	ID, Name, Address, Icon, Hours string
	At                             Point
	Rating                         float64
	Reviews                        int
	Open                           bool
	Photo                          *ui.Bitmap
}

// placeMark is a place's icon, a map pin by default.
func placeMark(name string) string {
	if name == "" {
		return "map-pin"
	}
	return name
}

// checkPlace panics unless p is a named, real place.
func checkPlace(component string, p Place) {
	if strings.TrimSpace(p.Name) == "" || !(p.Rating >= 0 && p.Rating <= 5) || p.Reviews < 0 {
		panic(fmt.Sprintf("geo: %s place %q needs a name, rating 0 to 5 and reviews >= 0", component, p.Name))
	}
	valid(component, p.Name, p.At)
}

// PlaceCardOptions word the card; Reviews formats the count.
type PlaceCardOptions struct{ Open, Closed, Reviews string }

// PlaceCard shows a place with its photo, rating and hours.
func PlaceCard(place func() Place, o PlaceCardOptions) ui.Element {
	def(&o.Open, "Open")
	def(&o.Closed, "Closed")
	def(&o.Reviews, "(%s)")
	read := optional(place)
	now := checked(func() Place {
		p := read()
		checkPlace("PlaceCard", p)
		return p
	})
	grouped := number()
	return card().Style(clip).Children(func() {
		ui.Show(func() bool { return now.Get().Photo != nil }, func() {
			ui.Box().Style(filled, clip, s.Height(s.Auto), s.AspectRatio(2.4)).Children(func() {
				photo := ui.Image(func() ui.ImageSource {
					if b := now.Get().Photo; b != nil {
						return b
					}
					return nil
				}).Fit(ui.Cover).Style(s.Size(s.Fill))
				kit.Arrive(photo, kit.From{Scale: 1.08, Fade: 1}, 0)
			})
		})
		ui.Column().BaseStyle(s.Gap(8), s.Padding(16)).Style(filled).Children(func() {
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(12)).Style(filled).Children(func() {
				tile(func() string { return placeMark(now.Get().Icon) }, always(s.Palette.Accent), 10)
				ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
					ui.Text(func() string { return now.Get().Name }).Style(rem(0.95), bold, filled)
					address := func() string { return now.Get().Address }
					when(address, func() { kit.Muted(address).Style(rem(0.76), filled) })
				})
			})
			ui.Show(func() bool { return now.Get().Rating > 0 }, func() {
				ui.Box().BaseStyle(row, s.Gap(6)).Style(filled).Children(func() {
					ui.Text(func() string { return strconv.FormatFloat(now.Get().Rating, 'f', 1, 64) }).
						Style(rem(0.8), bold, kept, s.SingleLine(true))
					rating(func() float64 { return now.Get().Rating }, 3.5)
					kit.Muted(func() string { return fmt.Sprintf(o.Reviews, grouped(now.Get().Reviews)) }).
						Style(rem(0.74), rest, s.SingleLine(true))
				})
			})
			ui.Box().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
				ui.DynamicOn(func() bool { return now.Get().Open }, func(open bool) {
					state, ink := o.Closed, s.Palette.Danger
					if open {
						state, ink = o.Open, s.Palette.Success
					}
					chip := ui.Box().BaseStyle(badgeBase).Style(pill, s.Background(ink.Alpha(0.12)))
					kit.Arrive(chip, kit.From{Scale: 0.9, Fade: 1}, 0).Children(func() {
						ui.Box().BaseStyle(s.Size(6)).Style(pill, s.Background(ink))
						capped(ui.Text(state), 30).Style(rem(0.72), bold, s.TextColor(ink))
					})
				})
				hours := func() string { return now.Get().Hours }
				when(hours, func() {
					glyph("clock", 12).Style(muted)
					kit.Muted(hours).Style(rem(0.74), rest, s.SingleLine(true))
				})
			})
		})
	})
}
