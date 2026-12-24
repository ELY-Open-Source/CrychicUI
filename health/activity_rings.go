package health

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Ring is one activity goal; past Goal it laps.
type Ring struct {
	Label, Unit string
	Value, Goal int
}

// ActivityRingsOptions word the legend; Of takes value, goal and unit.
type ActivityRingsOptions struct{ Of string }

// ActivityRings closes three nested rings toward their goals.
func ActivityRings(rings func() [3]Ring, o ActivityRingsOptions) ui.Element {
	def(&o.Of, "%s / %s %s")
	names := func(all [3]Ring) []string { return []string{all[0].Label, all[1].Label, all[2].Label} }
	now := ui.NewMemo(func() (all [3]Ring) {
		if rings != nil {
			all = rings()
		}
		for _, r := range all {
			if strings.TrimSpace(r.Label) == "" || r.Goal < 1 || r.Value < 0 {
				panic(fmt.Sprintf("health: ActivityRings ring %q needs a label, a goal of 1 or more and a value of 0 or more", r.Label))
			}
		}
		unique("ActivityRings", names(all))
		return all
	})
	inks := [3]s.Color{s.Palette.Danger, s.Palette.Success, s.Palette.Accent}
	number := grouped()
	return card(across, s.Gap(20), s.Padding(16)).Role(ui.RoleGroup).Children(func() {
		plot := ui.Box().BaseStyle(s.Size(128)).Style(kept).Role(ui.RoleImage).
			Label(func() string { return strings.Join(names(now.Get()), ", ") })
		var grow, laps [3]*ui.Animated
		for i := range inks {
			grow[i] = drawIn(900*time.Millisecond, time.Duration(i)*150*time.Millisecond)
			// At most two laps show.
			laps[i] = ui.AnimateTo(func() float32 {
				r := now.Get()[i]
				return float32(min(2, float64(r.Value)/float64(r.Goal)))
			}, ui.Smooth)
		}
		ui.Effect(func() {
			for i := range inks {
				grow[i].Get()
				laps[i].Get()
			}
			plot.Repaint()
		})
		plot.Draw(kit.Inside(0, func(p *ui.Painter, b ui.Rect) {
			w, u := b.W*0.11, b.W/32
			cx, cy := b.X+b.W/2, b.Y+b.H/2
			for i, ink := range inks {
				rr := b.W/2 - w/2 - float32(i)*(w+u*0.75)
				share := grow[i].Peek() * laps[i].Peek()
				p.StrokePath(ring(cx, cy, rr), w, ink.Alpha(0.18))
				if share > 0 {
					p.StrokePath(ring(cx, cy, rr).Trim(0, min(1, share)), w, ink)
				}
				if share > 1 {
					p.StrokePath(ring(cx, cy, rr).Trim(0, share-1), w, mixed(p.Theme(), ink, s.Palette.Text, 0.25))
				}
			}
		}))
		ui.Column().BaseStyle(s.Gap(12)).Style(flexible).Children(func() {
			arrive := kit.Stagger()
			for i, ink := range inks {
				arrive(ui.Box().BaseStyle(across, s.Gap(8)).Style(filled)).Children(func() {
					ui.Box().BaseStyle(dotBase).Style(kept, s.Radius(999), s.Background(ink))
					ui.Column().BaseStyle(wordsBase).Style(flexible).Children(func() {
						kit.Muted(func() string { return now.Get()[i].Label }).Style(rem(0.72), fullLine)
						kit.Numeric(func() string {
							r := now.Get()[i]
							return fmt.Sprintf(o.Of, number(r.Value), number(r.Goal), r.Unit)
						}).Style(rem(0.9), bold, s.TextColor(ink), fullLine)
					})
				})
			}
		})
	})
}
