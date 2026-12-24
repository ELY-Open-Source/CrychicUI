package content

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ArticleOptions dress an article; zero Date or Minutes hides it.
type ArticleOptions struct {
	Author, Role, Tag string
	Photo, Cover      *ui.Bitmap
	Date              time.Time
	Minutes           int
	// DateFormat is a layout; Read formats minutes.
	DateFormat, Read string
}

// Article is a title, a byline and paragraphs.
func Article(title string, body []string, o ArticleOptions) ui.Element {
	def(&o.DateFormat, "Jan 2, 2006")
	def(&o.Read, "%d min read")
	if blank(title) || blank(o.Author) || len(body) == 0 || o.Minutes < 0 || o.Minutes > 600 {
		panic(fmt.Sprintf("content: Article %q needs an author, paragraphs and 0 to 600 minutes", title))
	}
	for _, p := range body {
		if blank(p) {
			panic(fmt.Sprintf("content: Article %q has a blank paragraph", title))
		}
	}
	return card().Style(clipped).Role(ui.RoleGroup).Children(func() {
		if o.Cover != nil {
			ui.Box().Style(filled, s.AspectRatio(16.0/5), clipped).Children(func() { picture(o.Cover) })
		}
		ui.Column().BaseStyle(s.Gap(16), s.Padding(24)).Style(filled).Children(func() {
			ui.Column().BaseStyle(s.Gap(8)).Style(filled).Children(func() {
				if o.Tag != "" {
					say(o.Tag, 0.72, bold, accented, fullLine)
				}
				kit.Arrive(say(title, 1.4, bold, filled), rising, 0)
			})
			articleBy(o)
			ui.Box().Style(filled, s.Height(1), s.Background(s.Palette.Border))
			ui.Column().BaseStyle(s.Gap(12)).Style(filled).Children(func() {
				arrive := kit.Stagger()
				for i, p := range body {
					size, ink := float32(0.9), s.Palette.Text.Alpha(0.86)
					if i == 0 {
						size, ink = 1.02, s.Palette.Text
					}
					arrive(say(p, size, filled, s.TextColor(ink), s.LineHeight(1.65)))
				}
			})
		})
	})
}

// articleBy is the author beside role, date and read time.
func articleBy(o ArticleOptions) {
	date, read := "", ""
	if !o.Date.IsZero() {
		date = o.Date.Format(o.DateFormat)
	}
	if o.Minutes > 0 {
		read = fmt.Sprintf(o.Read, o.Minutes)
	}
	ui.Box().BaseStyle(across, s.Gap(10)).Style(filled).Children(func() {
		avatar(o.Author, o.Photo, 9)
		ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
			say(o.Author, 0.86, bold, fullLine)
			meta(o.Role, date, read)
		})
	})
}

// picture fills its box, easing down from a larger size.
func picture(img *ui.Bitmap) {
	kit.Arrive(ui.Image(img).Fit(ui.Cover).Style(s.Size(s.Fill)), kit.From{Scale: 1.06, Fade: 1}, 0)
}
