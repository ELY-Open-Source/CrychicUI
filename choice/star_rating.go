package choice

import (
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	starRow = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(2), s.AlignSelf(s.Start))
	bounce  = []ui.Keyframe{{Value: 1}, {At: 120 * time.Millisecond, Value: 1.3, Ease: ui.EaseOut}, {At: 360 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}}
)

// StarRatingOptions tune a StarRating.
type StarRatingOptions struct {
	// Max is the number of stars; 5 when zero.
	Max int
}

// StarRating is previewing stars; the chosen star bounces.
func StarRating(label string, value *ui.Signal[int], o StarRatingOptions) ui.Element {
	const bad = "StarRating needs a label and a value from 0 to Max"
	if o.Max == 0 {
		o.Max = 5
	}
	if o.Max < 1 {
		panic("choice: " + bad)
	}
	within(bad, label, value, 0, o.Max)
	hover, scales := ui.NewSignal(-1), make([]*ui.Animated, o.Max)
	var start ui.Element
	root := ui.Row().Focusable().Label(label).Role(ui.RoleSlider).BaseStyle(starRow).
		Range(0, float64(o.Max), func() float64 { return float64(value.Get()) }).Step(1)
	set := func(v int) {
		v = min(o.Max, max(0, v))
		if v == value.Peek() {
			return
		}
		value.Set(v)
		if v > 0 {
			scales[v-1].Play(bounce)
		}
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("StarRating", "rated", "value", v)
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		switch lineKey(root, start, k.Key) {
		case ui.KeyRight, ui.KeyUp:
			set(value.Peek() + 1)
		case ui.KeyLeft, ui.KeyDown:
			set(value.Peek() - 1)
		case ui.KeyHome:
			set(0)
		case ui.KeyEnd:
			set(o.Max)
		default:
			return false
		}
		return true
	})
	return root.Children(func() {
		start = startMark()
		for i := range o.Max {
			scales[i] = ui.NewAnimated(1, ui.Animation{})
			star := ui.Box().Style(s.Width(kit.Rem(1.5)), s.Height(kit.Rem(1.5)), s.NoShrink(true), s.Cursor(s.CursorPointer),
				ui.LivePose(ui.AnimatedPose{Scale: scales[i]}))
			star.OnClick(func() {
				if value.Peek() == i+1 {
					set(0)
				} else {
					set(i + 1)
				}
				root.Focus(ui.FocusOptions{NoRing: true})
			}).OnHover(func(in bool) {
				if in {
					hover.Set(i)
				} else if hover.Peek() == i {
					hover.Set(-1)
				}
			}).Draw(func(p *ui.Painter, r ui.Rect) {
				filled, col := i < value.Peek(), s.Palette.Warning
				if at := hover.Peek(); at >= 0 {
					filled, col = i <= at, s.Palette.Warning.Alpha(0.6)
				}
				if filled {
					p.FillPath(starPath(r), col)
				} else {
					p.StrokePath(starPath(r), 1.2, s.Palette.TextMuted)
				}
			})
			ui.Effect(func() {
				value.Get()
				hover.Get()
				star.Repaint()
			})
		}
	})
}

// startMark is an unseen point where its parent's lines start.
func startMark() ui.Element {
	return ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Size(0, 0))
}

// lineKey swaps Left and Right if root is mirrored.
func lineKey(root, start ui.Element, key ui.Key) ui.Key {
	if r := root.LayoutBounds(); start.LayoutBounds().X > r.X+r.W/2 {
		switch key {
		case ui.KeyLeft:
			return ui.KeyRight
		case ui.KeyRight:
			return ui.KeyLeft
		}
	}
	return key
}

// starPath is a five-pointed star in r.
func starPath(r ui.Rect) *ui.Path {
	var path ui.Path
	cx, cy := r.X+r.W/2, r.Y+r.H/2+r.H*0.04
	for i := range 10 {
		rad := r.W * 0.48
		if i%2 == 1 {
			rad = r.W * 0.2
		}
		a := float64(i)*math.Pi/5 - math.Pi/2
		x, y := cx+rad*float32(math.Cos(a)), cy+rad*float32(math.Sin(a))
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Close()
	return &path
}
