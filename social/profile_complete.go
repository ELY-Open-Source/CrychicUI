package social

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProfileStep is one profile completion step.
type ProfileStep struct {
	ID, Title string
	Done      bool
}

// ProfileCompleteOptions word the card; Complete takes done and total.
type ProfileCompleteOptions struct{ Title, Complete, Done string }

func stepID(p ProfileStep) string { return p.ID }

// ProfileComplete shows steps needed to finish a profile.
func ProfileComplete[V ui.ListValue[ProfileStep]](steps V, o ProfileCompleteOptions) ui.Element {
	all := listed(steps, stepID, "social: ProfileComplete needs steps", func(all []ProfileStep) {
		for _, step := range all {
			if step.Title == "" {
				panic(fmt.Sprintf("social: ProfileComplete step %q needs a title", step.ID))
			}
		}
		unique("ProfileComplete", column(all, stepID))
	})
	def(&o.Title, "Complete your profile")
	def(&o.Complete, "%d/%d complete")
	def(&o.Done, "All set")
	total := func() int { return len(all.Get().ids) }
	done := ui.NewMemo(func() int {
		n := 0
		for _, step := range all.Get().at {
			if step.item.Done {
				n++
			}
		}
		return n
	})
	return card().Role(ui.RoleGroup).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(12), s.Padding(14)).Style(filled).Children(func() {
			share := func() float32 { return float32(done.Get()) / float32(max(1, total())) }
			fill := ui.AnimateTo(share, ui.Smooth)
			meter := ui.Box().BaseStyle(centered, s.Size(56)).Style(kept).Role(ui.RoleProgress).Label(o.Title).
				Range(0, 1, func() float64 { return float64(share()) })
			meter.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				one := r.W / 56
				cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-3*one
				p.StrokePath(ring(cx, cy, rad), 5*one, s.Palette.SurfaceHover)
				if at := fill.Peek(); at > 0 {
					p.StrokePath(ring(cx, cy, rad).Trim(0, at), 5*one, s.Palette.Success)
				}
			}))
			repaint(meter, fill.Get)
			meter.Children(func() {
				kit.Numeric(func() string { return fmt.Sprintf("%d%%", done.Get()*100/max(1, total())) }).Style(size(0.82), bold, kept)
			})
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				ui.Text(o.Title).Style(size(0.95), bold, filled)
				kit.Numeric(func() string { return fmt.Sprintf(o.Complete, done.Get(), total()) }).Style(size(0.78), muted)
			})
			ui.Show(func() bool { return total() > 0 && done.Get() == total() }, func() {
				kit.Arrive(kit.Chip(o.Done, s.Palette.Success), kit.From{Scale: 0.6, Fade: 1}, 0)
			})
		})
		ui.Column().BaseStyle(s.Gap(2), s.Padding(0, 6, 6, 6)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			each(all, func(_ string, at func() spot[ProfileStep]) {
				ready := func() bool { return at().item.Done }
				row := ui.Box().BaseStyle(rowBase).Style(filled, recolor, s.Radius(kit.Radius(1)),
					either(ready, s.Background(s.Palette.Background), lit))
				arrive(row).Children(func() {
					glyph(pick(ready, "circle-check-big", "circle"), 18).Style(muted, s.When(ready, s.TextColor(s.Palette.Success)))
					ui.Text(func() string { return at().item.Title }).
						Style(size(0.85), restLine, s.When(ready, muted, s.Strikethrough(true)))
					ui.Show(func() bool { return !ready() }, func() { glyph("chevron-right", 16).Style(muted) })
				})
			})
		})
	})
}
