package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlipCard shows front or back; a click turns it over.
func FlipCard(label string, flipped *ui.Signal[bool], front, back func()) ui.Element {
	if label == "" || flipped == nil || front == nil || back == nil {
		panic("motion: FlipCard needs a label, a flipped pointer and two faces")
	}
	root := ui.ButtonBase().Label(label).Checked(flipped)
	kit.OnClick(root, sound.Swipe, func() {
		flipped.Set(!flipped.Peek())
		root.SetChanged()
		kit.Log("FlipCard", "flipped", "back", flipped.Peek())
	})
	turn, depth := ui.AnimateTo(func() float32 { return 180 * unit(flipped.Get()) }, ui.Snappy), kit.Space(200)
	face := func(from float32, content func()) {
		kit.Card().BaseStyle(s.Padding(16)).Style(cell, s.BackfaceHidden(true), ui.LivePose(func() s.Transform {
			return s.Transform{RotateY: turn.Get() + from, Perspective: depth()}
		})).Children(content)
	}
	return kit.Press(root).Children(func() {
		ui.Box().Style(piled).Children(func() {
			face(0, front)
			face(180, back)
		})
	})
}
