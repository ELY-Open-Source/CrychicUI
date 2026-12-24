package shop

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Review is one customer review; Title is optional.
type Review struct {
	ID            string
	Rating        int
	Author, Title string
	Text          string
	Helpful       int
}

// ReviewsOptions word the summary; Count takes the number of reviews.
type ReviewsOptions struct{ Count string }

func validReview(component string, r Review) {
	if r.Rating < 1 || r.Rating > 5 || r.Author == "" || r.Text == "" || r.Helpful < 0 {
		panic(fmt.Sprintf("shop: %s review by %q needs a rating 1..5, text and helpful votes", component, r.Author))
	}
}

// Reviews shows the average, bars per star and the reviews.
func Reviews[V ui.ListValue[Review]](reviews V, o ReviewsOptions) ui.Element {
	const text = "shop: Reviews needs reviews"
	read := kit.List[Review](reviews)
	if read == nil {
		panic(text)
	}
	def(&o.Count, "%d reviews")
	list := listed(read, func(r Review) string { return r.ID }, "shop: Reviews", func(all []Review) {
		if len(all) == 0 {
			panic(text)
		}
		for _, r := range all {
			validReview("Reviews", r)
		}
	})
	mean := func() float64 {
		sum := 0
		for _, r := range list.all.Get() {
			sum += r.Rating
		}
		return float64(sum) / float64(list.count())
	}
	average := func() string { return fmt.Sprintf("%.1f", mean()) }
	return kit.Card().Style(filled).Role(ui.RoleGroup).Label(average).Children(func() {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(20), s.Padding(12)).Style(filled, below).Children(func() {
			ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center), s.Justify(s.Center)).Style(kept).Children(func() {
				kit.Numeric(average).Style(size(2.2), bold)
				stars(mean, 3.5)
				kit.Muted(func() string { return fmt.Sprintf(o.Count, list.count()) }).Style(size(0.75))
			})
			ui.Column().BaseStyle(s.Gap(6), s.Justify(s.Center)).Style(rest).Children(func() {
				for n := 5; n >= 1; n-- {
					reviewBar(n, func() int {
						k := 0
						for _, r := range list.all.Get() {
							k += int(unit(r.Rating == n))
						}
						return k
					}, list.count)
				}
			})
		})
		ui.Column().BaseStyle(s.Padding(4, 12, 8, 12)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			list.each(func(id string, r func() Review) {
				line := ui.Row().BaseStyle(topRow, s.Gap(10), s.Padding(8, 0)).Style(filled, below, lastEdge(list.last(id)))
				stagger(line).Children(func() { reviewLine(r) })
			})
		})
	})
}

// reviewBar is one rating's share of all reviews.
func reviewBar(stars int, n, all func() int) {
	ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
		kit.Numeric(strconv.Itoa(stars)).BaseStyle(s.Width(12)).Style(size(0.75), kept)
		at := grow(700*time.Millisecond, func() float32 { return float32(n()) / float32(all()) })
		fills(ui.Box().BaseStyle(s.Height(8)).Style(s.Grow(1), pill, s.Background(s.Palette.Surface)), at, true, inked(s.Palette.Warning))
		kit.Numeric(func() string { return strconv.Itoa(n()) }).BaseStyle(s.Width(24)).Style(size(0.75), muted, kept, s.TextAlign(s.End))
	})
}

func reviewLine(r func() Review) {
	author, title := func() string { return r().Author }, func() string { return r().Title }
	avatar(author, nil, 8).Style(size(0.7))
	ui.Column().BaseStyle(s.Gap(3)).Style(rest).Children(func() {
		ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			ui.Text(author).Style(bold, size(0.85), rest, s.SingleLine(true))
			stars(func() float64 { return float64(r().Rating) }, 3)
		})
		when(title, func() { ui.Text(title).Style(bold, size(0.85)) })
		ui.Text(func() string { return r().Text }).Style(size(0.85), muted)
	})
}
