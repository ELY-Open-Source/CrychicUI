package form

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Step is one step of a StepHeader or a Wizard.
type Step struct{ ID, Title string }

var (
	pop = []ui.Keyframe{{Value: 1}, {At: 120 * time.Millisecond, Value: 1.2}, {At: 280 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}

	stepLook = s.Of(eased, s.Radius(999), s.Background(s.Palette.Background), s.TextColor(s.Palette.TextMuted),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	stepOn = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
)

// place is where the step id stands, -1 for none.
func place(steps []Step, id string) int {
	return slices.IndexFunc(steps, func(p Step) bool { return p.ID == id })
}

// StepHeader numbers steps; connectors fill and the current step pops.
func StepHeader[C ui.StringValue](steps []Step, current C) ui.Element {
	needs("StepHeader", "current", current)
	kit.Unique(steps, func(p Step) string { return p.ID }, "form: StepHeader")
	read := str(current)
	at := ui.NewMemo(func() int {
		i := place(steps, read())
		if i < 0 {
			panic(fmt.Sprintf("form: StepHeader step %d of %d", i, len(steps)))
		}
		return i
	})
	last, scales := at.Peek(), make([]*ui.Animated, len(steps))
	for i := range scales {
		scales[i] = ui.NewAnimated(1, ui.Animation{})
	}
	ui.Watch(at.Get, func(now, _ int) {
		if now != last {
			last = now
			scales[now].Play(pop)
		}
	})
	return line().Children(func() {
		for i, p := range steps {
			reached := func() bool { return i <= at.Get() }
			if i > 0 {
				connector(reached)
			}
			ui.Box().BaseStyle(centered, s.Size(28, 28)).Style(stepLook, s.When(reached, stepOn),
				ui.LivePose(ui.AnimatedPose{Scale: scales[i]})).Children(func() {
				ui.Show(func() bool { return i < at.Get() }, func() { ui.Icon(icon.Must("check")).Style(small) }, func() {
					ui.Text(fmt.Sprint(i+1)).Style(s.FontSize(kit.Rem(0.85)), s.FontWeight(600))
				})
			})
			ui.Text(p.Title).Style(single, s.When(func() bool { return !reached() }, s.TextColor(s.Palette.TextMuted)))
		}
	})
}

// connector is a line that fills while on holds.
func connector(on func() bool) {
	fill := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Smooth)
	bar := ui.Box().BaseStyle(s.Height(2)).Style(s.Grow(1), s.Radius(999))
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, s.Palette.Border, r.H/2)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill.Peek(), H: r.H}, s.Palette.Accent, r.H/2)
	})
	ui.Effect(func() {
		fill.Get()
		bar.Repaint()
	})
}
