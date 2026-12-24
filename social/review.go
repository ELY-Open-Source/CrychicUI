package social

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReviewData is one review; Title and Time are optional.
type ReviewData struct {
	ID, Title, Time string
	Author          User
	Rating          int
	Text            string
	Photos          []ui.ImageSource
}

// Review shows a star review with photos.
func Review(review ReviewData) ui.Element {
	validUser("Review", review.Author)
	if review.ID == "" || review.Rating < 1 || review.Rating > 5 || review.Text == "" {
		panic(fmt.Sprintf("social: Review %q needs id, text and a 1-5 rating", review.ID))
	}
	for i, photo := range review.Photos {
		if photo == nil {
			panic(fmt.Sprintf("social: Review %q photo %d is nil", review.ID, i))
		}
	}
	return card(s.Gap(10), s.Padding(14)).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(10)).Style(filled).Children(func() {
			ui.Column().Style(flexible).Children(func() { byline(always(review.Author), always(review.Time)) })
			stars(review.Rating)
		})
		if review.Title != "" {
			ui.Text(review.Title).Style(size(0.92), bold, filled)
		}
		ui.Text(review.Text).Style(size(0.85), filled)
		if len(review.Photos) == 0 {
			return
		}
		ui.Box().BaseStyle(across, s.Gap(6)).Style(filled).Children(func() {
			arrive, shown := kit.Stagger(), min(len(review.Photos), 4)
			for i, photo := range review.Photos[:shown] {
				thumb := ui.Box().BaseStyle(s.Size(72)).Style(kept, clipped, s.Radius(kit.Radius(1)), s.Background(s.Palette.SurfaceHover))
				arrive(thumb).Children(func() {
					cover(always(photo))
					if i == shown-1 && len(review.Photos) > shown {
						ui.Box().BaseStyle(centered).Style(s.Position(s.Absolute), s.Insets(0), s.Background(s.Palette.Text.Alpha(0.5)),
							s.TextColor(s.Palette.Background)).Children(func() {
							ui.Text(fmt.Sprintf("+%d", len(review.Photos)-shown)).Style(size(0.9), bold, kept)
						})
					}
				})
			}
		})
	})
}
