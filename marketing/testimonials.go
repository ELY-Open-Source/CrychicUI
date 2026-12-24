package marketing

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Quote is one testimonial; zero Rating hides the stars.
type Quote struct {
	ID, Text, Name, Role string
	Photo                *ui.Bitmap
	Rating               int
}

// TestimonialsOptions word the carousel; Dot takes the quote number.
type TestimonialsOptions struct {
	// Title follows; nil or empty shows none.
	Title           func() string
	Prev, Next, Dot string
}

// Testimonials pages through quotes, at holding an ID; cue Swipe.
func Testimonials(quotes []Quote, at *ui.Signal[string], o TestimonialsOptions) ui.Element {
	def(&o.Prev, "Previous quote")
	def(&o.Next, "Next quote")
	def(&o.Dot, "Quote %d")
	title := orZero(o.Title)
	label := ui.Untrack(title)
	bad := fmt.Sprintf("marketing: Testimonials %q needs quotes and a position among them", label)
	if len(quotes) == 0 || at == nil {
		panic(bad)
	}
	for _, q := range quotes {
		if blank(q.Text) || blank(q.Name) || q.Rating < 0 || q.Rating > 5 {
			panic(fmt.Sprintf("marketing: Testimonials quote by %q needs text, a name and a rating of 0 to 5", q.Name))
		}
	}
	id := func(q Quote) string { return q.ID }
	kit.Unique(quotes, id, fmt.Sprintf("marketing: Testimonials %q", label))
	place := ui.NewMemo(func() int {
		i := slices.Index(column(quotes, id), at.Get())
		if i < 0 {
			panic(bad)
		}
		return i
	})
	root := card(s.Gap(16), s.Padding(24, 20)).Role(ui.RoleGroup)
	move := func(to int) {
		if to < 0 || to >= len(quotes) || to == place.Get() {
			return
		}
		at.Set(quotes[to].ID)
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("Testimonials", "moved", "index", to)
	}
	return root.Children(func() {
		ui.Show(func() bool { return title() != "" }, func() { say(title, 1.1, bold, midText) })
		kit.Slide(place.Get, func(i int) { quoteCard(quotes[i]) })
		ui.Box().BaseStyle(across, s.Gap(12), s.Justify(s.Center)).Style(filled).Children(func() {
			arrow(o.Prev, "chevron-left").Disabled(func() bool { return place.Get() == 0 }).
				OnClick(func() { move(place.Get() - 1) })
			ui.Box().BaseStyle(across, s.Gap(6)).Children(func() {
				for i := range quotes {
					quoteDot(fmt.Sprintf(o.Dot, i+1), func() bool { return place.Get() == i }, func() { move(i) })
				}
			})
			arrow(o.Next, "chevron-right").Disabled(func() bool { return place.Get() == len(quotes)-1 }).
				OnClick(func() { move(place.Get() + 1) })
		})
	})
}

// quoteDot is a page dot, wide while on.
func quoteDot(label string, on func() bool, pick func()) {
	ui.ButtonBase().BaseStyle(s.Height(8)).Style(kept, pill, snappy, widening(2, 4, on), s.Background(s.Palette.Border),
		s.Hover(s.Background(s.Palette.TextMuted)), s.Checked(s.Background(s.Palette.Accent))).
		Label(label).Checked(on).OnClick(pick)
}

// quoteCard is a quote with its stars and author.
func quoteCard(q Quote) {
	ui.Column().BaseStyle(s.Gap(12), s.Align(s.Center)).Style(filled).Children(func() {
		glyph("quote", 28).Style(s.TextColor(s.Palette.Accent.Alpha(0.6)))
		if q.Rating > 0 {
			ui.Box().BaseStyle(across, s.Gap(2)).Style(s.TextColor(s.Palette.Warning)).Children(func() {
				for range q.Rating {
					glyph("star", 14)
				}
			})
		}
		say(q.Text, 1, midText)
		ui.Box().BaseStyle(across, s.Gap(10)).Children(func() {
			avatar(always(q.Name), always(q.Photo), 9)
			ui.Column().BaseStyle(s.Gap(1)).Style(s.MinWidth(0)).Children(func() {
				say(q.Name, 0.84, bold, kept, line).BaseStyle(s.MaxWidth(240))
				if q.Role != "" {
					mute(q.Role, 0.72, kept, line).BaseStyle(s.MaxWidth(240))
				}
			})
		})
	})
}
