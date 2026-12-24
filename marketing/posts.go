package marketing

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Post is a blog post; zero Minutes hides read time.
type Post struct {
	ID, Title, Excerpt, Tag, Author string
	Photo, Cover                    *ui.Bitmap
	Date                            time.Time
	Minutes                         int
}

// PostWords word a post; Date is a layout, Read minutes.
type PostWords struct{ Date, Read string }

func (w *PostWords) fill() {
	def(&w.Date, "Jan 2, 2006")
	def(&w.Read, "%d min read")
}

func validPost(component string, p Post) {
	if blank(p.Title) || blank(p.Author) || p.Date.IsZero() || p.Minutes < 0 || p.Minutes > 600 {
		panic(fmt.Sprintf("marketing: %s post %q needs an author, a date and 0 to 600 minutes", component, p.Title))
	}
}

// meta is read time then the date, which truncates.
func meta(post func() Post, w PostWords) {
	ui.Box().BaseStyle(across, s.Gap(6)).Style(filled, s.MinWidth(0)).Children(func() {
		ui.Show(func() bool { return post().Minutes > 0 }, func() {
			// Read time gets at most half the line.
			mute(func() string { return fmt.Sprintf(w.Read, post().Minutes) }, 0.72, kept, s.MaxWidth(s.Percent(50)), line)
			dot()
		})
		mute(func() string { return post().Date.Format(w.Date) }, 0.72, restLine)
	})
}
