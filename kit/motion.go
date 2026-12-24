package kit

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// An element keeps one Animate: Press and Lift share this.
var snappy = ui.Animate(&ui.Transition{Animation: ui.Snappy})

// Press shrinks e while it is pressed.
func Press(e ui.Element) ui.Element {
	needLive(e, "kit: Press requires live e element")
	return e.Style(snappy, s.Pressed(s.Scale(0.97)))
}

// Lift raises e 2 DIP while it is hovered.
func Lift(e ui.Element) ui.Element {
	needLive(e, "kit: Lift requires live e element")
	return e.Style(snappy, s.Hover(s.Y(-2)))
}

// From is where an arrival starts; zero is rest.
type From struct{ X, Y, Scale, Fade float32 }

// Arrive eases e to rest as it is first built.
func Arrive(e ui.Element, from From, delay time.Duration) ui.Element {
	needLive(e, "kit: Arrive requires live e element")
	if !finite(from.X) || !finite(from.Y) {
		panic(fmt.Sprintf("kit: Arrive invalid From offset (%v, %v) (must be finite)", from.X, from.Y))
	}
	if !finite(from.Scale) || from.Scale < 0 {
		panic(fmt.Sprintf("kit: Arrive invalid From.Scale %v (finite >=0)", from.Scale))
	}
	if !(from.Fade >= 0 && from.Fade <= 1) {
		panic(fmt.Sprintf("kit: Arrive invalid From.Fade %v (0 to 1)", from.Fade))
	}
	if delay < 0 {
		panic(fmt.Sprintf("kit: Arrive invalid delay %v (>=0)", delay))
	}
	ease := func(start, rest float32, fade bool) *ui.Animated {
		return ui.Keyframes([]ui.Keyframe{{Value: start}, {At: 200 * time.Millisecond, Value: rest, Ease: ui.EaseOut}},
			ui.KeyframeOptions{Delay: delay, NonMotion: fade})
	}
	var p ui.AnimatedPose
	if from.X != 0 {
		p.X = ease(from.X, 0, false)
	}
	if from.Y != 0 {
		p.Y = ease(from.Y, 0, false)
	}
	if from.Scale != 0 {
		p.Scale = ease(from.Scale, 1, false)
	}
	if p != (ui.AnimatedPose{}) {
		e.Style(ui.LivePose(p))
	}
	if from.Fade != 0 {
		e.Style(ui.LiveOpacity(ease(1-from.Fade, 1, true)))
	}
	return e
}

// finite is false for NaN and the infinities.
func finite(v float32) bool { return math.Abs(float64(v)) <= math.MaxFloat32 }

// Stagger returns a row's arrival, delayed in a young list.
func Stagger() func(row ui.Element) ui.Element {
	c, rise, made := ui.Current(), Space(1), 0
	born := c.Now()
	return func(row ui.Element) ui.Element {
		needLive(row, "kit: Stagger requires live row element")
		var delay time.Duration
		if c.Now().Sub(born) < time.Second {
			if made == 0 {
				// It runs once this build is done.
				c.Post(func() { made = 0 })
			}
			delay = time.Duration(min(made, 8)) * 40 * time.Millisecond
			made++
		}
		return Arrive(row, From{Y: ui.Untrack(rise), Fade: 1}, delay)
	}
}

// moving animates looks, place and size alike.
func moving(a ui.Animation) s.Attr {
	return ui.Animate(&ui.Transition{Animation: a, Colors: true, Opacity: true, Shadow: true, Pose: true, Position: true, Size: true})
}

var (
	// Enter fades an element in from 4 DIP below.
	Enter = s.Of(moving(ui.Animation{Duration: 160 * time.Millisecond}),
		s.Enter(s.Y(4), s.Opacity(0)), s.Exit(s.Y(4), s.Opacity(0)))
	// Pop scales an element in and out with a bounce.
	Pop = s.Of(moving(ui.Bouncy), s.Enter(s.Scale(0.9), s.Opacity(0)), s.Exit(s.Scale(0.9), s.Opacity(0)))

	// ChildExit redirects only what has an Exit.
	sliding = s.Of(moving(ui.Animation{Duration: 200 * time.Millisecond}), s.Exit(s.Opacity(0)))
)

// Slide keys content, sliding in toward the side moved to.
func Slide(key func() int, content func(key int)) ui.Element {
	if key == nil {
		panic("kit: Slide requires non-nil key")
	}
	if content == nil {
		panic("kit: Slide requires non-nil content")
	}
	c, space := ui.Current(), Space(8)
	var last int
	var reach, shift float32
	return ui.Box().Style(s.Overflow(s.Clip)).
		ChildExit(s.Dynamic(func() s.Attr { return s.Of(s.X(-shift), s.Opacity(0)) })).
		Children(func() {
			ui.DynamicOn(func() int {
				k := key()
				if k != last {
					reach = space()
					if k < last {
						reach = -reach
					}
					last = k
				}
				return k
			}, func(k int) {
				shift = reach
				if ui.Untrack(c.Direction) == ui.RightToLeft {
					shift = -shift
				}
				ui.Column().Style(sliding, s.Enter(s.X(shift), s.Opacity(0))).Children(func() { content(k) })
			})
		})
}

// Resting makes e draggable; true once let go and still.
func Resting(e ui.Element, at *ui.Signal[ui.Point], o ui.DraggableOptions) *ui.Memo[bool] {
	needLive(e, "kit: Resting requires live e element")
	if o.Dragging == nil {
		o.Dragging = ui.NewSignal(false)
	}
	settled, onSettle := ui.NewSignal(true), o.OnSettle
	o.OnSettle = func(p ui.Point) {
		settled.Set(true)
		if onSettle != nil {
			onSettle(p)
		}
	}
	ui.Watch(o.Dragging.Get, func(held, _ bool) {
		if held {
			settled.Set(false)
		}
	})
	going := e.Draggable(at, o).Transitioning()
	return ui.NewMemo(func() bool {
		still, glides := settled.Get(), going.Get()
		return still && !glides
	})
}
