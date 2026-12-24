package shop

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReviewCardOptions word the helpful vote, "%d" taking the count.
type ReviewCardOptions struct{ Helpful string }

// ReviewCard shows a review and a helpful vote; cue Pop.
func ReviewCard(review func() Review, helpful *ui.Signal[bool], o ReviewCardOptions) ui.Element {
	if review == nil {
		validReview("ReviewCard", Review{})
	}
	now := valid(review, func(r Review) {
		validReview("ReviewCard", r)
		if helpful == nil {
			panic(fmt.Sprintf("shop: ReviewCard by %q needs bound state", r.Author))
		}
	})
	ui.Untrack(now) // a nil helpful panics before its use
	def(&o.Helpful, "Helpful (%d)")
	author := func() string { return now().Author }
	full := func() bool { return now().Helpful == math.MaxInt }
	label := func() string {
		n := now().Helpful
		if helpful.Get() && !full() {
			n++
		}
		return fmt.Sprintf(o.Helpful, n)
	}
	root := card(8, s.Gap(8), s.Padding(12)).Role(ui.RoleGroup).Label(author)
	return root.Children(func() {
		ui.Row().BaseStyle(row, s.Gap(10)).Style(filled).Children(func() {
			avatar(author, nil, 9).Style(size(0.75))
			ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
				ui.Text(author).Style(bold, line)
				stars(func() float64 { return float64(now().Rating) }, 3.5)
			})
		})
		title := func() string { return now().Title }
		when(title, func() { ui.Text(title).Style(bold) })
		ui.Text(func() string { return now().Text }).Style(size(0.9), s.LineHeight(1.5))
		b := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Padding(4, 10)).Label(label).Checked(helpful).Style(hug, pill, chip).
			Disabled(func() bool { return helpful.Get() || full() }))
		kit.OnClick(b, sound.Pop, func() {
			helpful.Set(true)
			root.SetChanged()
			kit.Log("ReviewCard", "helpful")
		}).Children(func() {
			ui.Row().BaseStyle(row, s.Gap(6)).Children(func() {
				glyph("thumbs-up", 14).Style(hop(helpful.Get, 0.6, -12))
				kit.Numeric(label).Style(size(0.8), kept)
			})
		})
	})
}

// avatar is n units wide; nil image shows initials.
func avatar(name func() string, image func() *ui.Bitmap, n float32) ui.Element {
	return display.Avatar(name, image).Style(s.Size(kit.Space(n)), kept)
}
