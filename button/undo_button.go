package button

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UndoButtonOptions tune an UndoButton.
type UndoButtonOptions struct {
	// Duration is the time before committing.
	Duration time.Duration
	// OnCommit runs when the time is up without an undo.
	OnCommit func()
}

// UndoButton drains a ring before committing or undoing.
func UndoButton[L ui.StringValue](label L, onUndo func(), o UndoButtonOptions) ui.Element {
	if o.Duration < 0 {
		panic("button: UndoButton duration must be positive")
	}
	if o.Duration == 0 {
		o.Duration = 3 * time.Second
	}
	b := textBase("UndoButton", label).Style(surface)
	needs("UndoButton", label, "onUndo", onUndo)
	done := ui.NewSignal(false)
	left := ui.Keyframes([]ui.Keyframe{{Value: 1}, {At: o.Duration}})
	stop := ui.Current().After(o.Duration, func() {
		done.Set(true)
		kit.Log("UndoButton", "committed")
		if o.OnCommit != nil {
			o.OnCommit()
		}
	})
	ui.OnCleanup(stop)
	return b.Style(s.When(done, faded)).AccessDisabled(done).OnClick(func() {
		if done.Peek() {
			return
		}
		done.Set(true)
		stop()
		left.Jump(0)
		sound.Play(sound.Close)
		kit.Log("UndoButton", "undone")
		onUndo()
	}).Children(func() {
		clock := ui.Box().Style(small)
		clock.Draw(func(p *ui.Painter, r ui.Rect) {
			if left.Peek() > 0 {
				circle := (&ui.Path{}).Circle(r.X+r.W/2, r.Y+r.H/2, 6)
				p.StrokePath(circle.Trim(0, left.Peek()), 1.5, s.Palette.Accent)
			}
		})
		repaints(clock, left)
		words(label)
	})
}
