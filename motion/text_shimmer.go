package motion

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextShimmer loops a bright band over muted text.
func TextShimmer[V ui.StringValue](text V) ui.Element {
	read, band := words(text, "motion: TextShimmer needs text"), kit.Space(10)
	k := ui.Loop(2*time.Second, ui.Linear)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	size := root.Size()
	width := func() float32 { return size.Get().Width }
	x := func() float32 { return -band() + (width()+band())*k.Get() }
	return root.Children(func() {
		kit.Muted(read).Style(s.NoWrap(true))
		ui.Box().BaseStyle(s.Width(40)).Style(over, s.Top(0), s.Bottom(0), s.Left(0), s.Overflow(s.ClipX),
			ui.LivePose(func() s.Transform { return s.Transform{X: x()} })).Children(func() {
			ui.Text(read).Role(ui.RoleNone).Style(s.NoWrap(true), s.Width(width), s.NoShrink(true),
				ui.LivePose(func() s.Transform { return s.Transform{X: -x()} }))
		})
	})
}
