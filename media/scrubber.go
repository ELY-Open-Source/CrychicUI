package media

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrubberOptions tune a Scrubber.
type ScrubberOptions struct {
	// Step is a key's move; zero gives 1 s.
	Step time.Duration
}

// Scrubber scrubs pos; a preview frame rides over the track.
func Scrubber[V ui.ListValue[Photo]](label string, frames V, pos *ui.Signal[time.Duration], total time.Duration, o ScrubberOptions) ui.Element {
	all := pictures("Scrubber", label, frames)
	bad := fmt.Sprintf("media: Scrubber %q needs a total above 0, a pos within it and a step not negative", label)
	if pos == nil || total <= 0 || o.Step < 0 {
		panic(bad)
	}
	needs(func() bool { return pos.Get() >= 0 && pos.Get() <= total }, bad)
	if o.Step == 0 {
		o.Step = time.Second
	}
	rtl, pw, ph, kw, room := mirrored(), kit.Space(28), kit.Space(16), kit.Space(3.5), kit.Space(6)
	root := ui.Column().BaseStyle(s.Gap(4)).Style(wide)
	return root.Children(func() {
		lane := ui.Box().Style(wide, s.Height(func() float32 { return ph() + room() }))
		slider, held := rail(root, "Scrubber", label, pos, total, o.Step, nil)
		over, x := ui.NewSignal(false), ui.NewSignal(float32(0))
		slider.OnHover(over.Set).OnPointerMove(func(px, _ float32) { x.Set(px) })
		width := func() float32 { return slider.Size().Get().Width }
		pointed := func() bool { return over.Get() && !held.Get() && width() > kw() }
		at := func() float32 {
			if !pointed() {
				return float32(pos.Get().Seconds() / total.Seconds())
			}
			f := max(0, min(1, (x.Get()-kw()/2)/(width()-kw())))
			if rtl() {
				f = 1 - f
			}
			return f
		}
		shown := func() bool { return held.Get() || slider.Focused() || pointed() }
		seen := ui.AnimateTo(func() float32 { return unit(shown()) }, ui.Snappy)
		left := func() float32 {
			w, mid := width(), kw()/2+at()*(width()-kw())
			if rtl() {
				mid = w - mid
			}
			return max(0, min(w-pw(), mid-pw()/2))
		}
		lane.Children(func() {
			ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center)).Style(absolute, s.Left(left), s.Top(0), s.Width(pw), s.Origin(0.5, 1),
				ui.LiveOpacity(seen), ui.LivePose(func() s.Transform { return s.Transform{Scale: 1 - 0.06*(1-seen.Get())} })).Children(func() {
				ui.Box().Style(s.Width(pw), s.Height(ph), s.Radius(kit.Radius(1)), clip, edged, sunk).Children(func() {
					ui.Image(func() ui.ImageSource {
						list := all()
						if len(list) == 0 {
							return nil
						}
						return list[min(len(list)-1, int(at()*float32(len(list))))].Image
					}).Fit(ui.Cover).Style(fill)
				})
				kit.Numeric(func() string { return clock(time.Duration(float64(at()) * float64(total))) }).Style(quiet, s.FontSize(kit.Rem(0.75)))
			})
		})
		between(func() string { return clock(pos.Get()) }, fixed(clock(total)))
	})
}
