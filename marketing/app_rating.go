package marketing

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AppRatingOptions word the summary; Ratings and One take the total.
type AppRatingOptions struct{ Store, Icon, Ratings, One string }

// tally is an app's counts with their sum and largest.
type tally struct {
	counts      [5]int
	total, most int
}

// AppRating is a store rating summary; counts[0] holds five stars.
func AppRating[V ui.FloatValue](score V, counts func() [5]int, o AppRatingOptions) ui.Element {
	def(&o.Store, "App Store")
	def(&o.Icon, "smartphone")
	def(&o.Ratings, "%s ratings")
	def(&o.One, "%s rating")
	bad := fmt.Sprintf("marketing: AppRating %q needs counts of 0 or more that sum without overflow", o.Store)
	if counts == nil {
		panic(bad)
	}
	read := num(score)
	at := ui.NewMemo(func() float64 {
		v := read()
		if !(v >= 0 && v <= 5) {
			panic(fmt.Sprintf("marketing: AppRating %q needs a score of 0 to 5, got %v", o.Store, v))
		}
		return v
	})
	sum := ui.NewMemo(func() tally {
		all := tally{counts: counts()}
		for _, n := range all.counts {
			if n < 0 || n > math.MaxInt-all.total {
				panic(bad)
			}
			all.total += n
			all.most = max(all.most, n)
		}
		return all
	})
	format := formatter()
	return card(s.Gap(16), s.Padding(20)).Role(ui.RoleGroup).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(10)).Style(filled).Children(func() {
			tile(o.Icon, s.Palette.Accent, 9)
			say(o.Store, 0.95, bold, restLine)
		})
		ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(20)).Style(filled).Children(func() {
			ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center)).Style(kept).Children(func() {
				kit.Numeric(func() string { return format(at.Get(), 1) }).Style(rem(2.6), bold, kept)
				rating(at.Get, 16)
				mute(func() string {
					text := o.Ratings
					if sum.Get().total == 1 {
						text = o.One
					}
					return fmt.Sprintf(text, format(sum.Get().total, 0))
				}, 0.74, kept, line).BaseStyle(s.MaxWidth(160))
			})
			ui.Column().BaseStyle(s.Gap(6)).Style(flexible, s.Basis(kit.Space(40))).Children(func() {
				for i := range 5 {
					ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
						mute(strconv.Itoa(5-i), 0.72, kept, s.TextAlign(s.End)).BaseStyle(s.Width(10))
						ratingBar(i, func() float32 {
							all := sum.Get()
							if all.most == 0 {
								return 0
							}
							return float32(all.counts[i]) / float32(all.most)
						})
						mute(func() string { return format(sum.Get().counts[i], 0) }, 0.7, kept, s.TextAlign(s.End), line).BaseStyle(s.Width(48))
					})
				}
			})
		})
	})
}

// ratingBar grows to share, later for lower rows.
func ratingBar(i int, share func() float32) {
	rise := ui.Keyframes([]ui.Keyframe{{}, {At: time.Duration(i)*80*time.Millisecond + 500*time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	at := ui.AnimateTo(share, ui.Smooth)
	bar := ui.Box().BaseStyle(s.Height(8)).Style(flexible, pill, s.Background(s.Palette.SurfaceHover))
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		if fill := at.Peek() * rise.Peek(); fill > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*fill), H: r.H}, s.Palette.Warning, r.H/2)
		}
	})
	repaint(bar, rise.Get, at.Get)
}
