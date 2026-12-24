package marketing

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BylineOptions word the byline; zero Minutes hides read time.
type BylineOptions struct {
	Role    string
	Minutes int
	PostWords
}

// Byline is an author with the date and read time.
func Byline(author string, photo *ui.Bitmap, date time.Time, o BylineOptions) ui.Element {
	o.fill()
	if blank(author) || date.IsZero() || o.Minutes < 0 || o.Minutes > 600 {
		panic(fmt.Sprintf("marketing: Byline %q needs a date and 0 to 600 minutes", author))
	}
	root := ui.Box().BaseStyle(across, s.Gap(12)).Style(filled)
	return kit.Arrive(root, noted, 0).Children(func() {
		kit.Arrive(avatar(always(author), always(photo), 10), kit.From{Scale: 0.7, Fade: 1}, 80*time.Millisecond)
		ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(6)).Style(filled, s.MinWidth(0)).Children(func() {
				say(author, 0.88, bold, kept, line).BaseStyle(s.MaxWidth(176))
				if o.Role != "" {
					dot()
					mute(o.Role, 0.78, line)
				}
			})
			meta(always(Post{Date: date, Minutes: o.Minutes}), o.PostWords)
		})
	})
}
