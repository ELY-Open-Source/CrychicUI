package motion

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PullRefreshOptions tune a PullRefresh.
type PullRefreshOptions struct {
	// Pull, Release and Busy name each stage; English when empty.
	Pull, Release, Busy string
}

// stage is what a PullRefresh tells above its content.
type stage struct {
	text, glyph string
	turn        float32
}

var headerLook = s.Of(over, s.Top(0), s.InsetStart(0), s.InsetEnd(0), s.Overflow(s.ClipY), s.TextColor(s.Palette.TextMuted))

// PullRefresh sets refreshing when content is pulled past a threshold.
func PullRefresh(refreshing *ui.Signal[bool], o PullRefreshOptions, content func()) ui.Element {
	if refreshing == nil || content == nil {
		panic("motion: PullRefresh needs a refreshing pointer and content")
	}
	if o.Pull == "" {
		o.Pull = "Pull to refresh"
	}
	if o.Release == "" {
		o.Release = "Release to refresh"
	}
	if o.Busy == "" {
		o.Busy = "Refreshing…"
	}
	reach, hold, give := kit.Space(12), kit.Space(10), kit.Space(60)
	y := ui.AnimateTo(func() float32 { return unit(refreshing.Get()) * hold() }, ui.Snappy)
	now := ui.NewMemo(func() stage {
		switch {
		case refreshing.Get():
			return stage{o.Busy, "loader-circle", 0}
		case y.Get() >= reach():
			return stage{o.Release, "arrow-down", 180}
		}
		return stage{o.Pull, "arrow-down", 0}
	})
	turn, spin := ui.AnimateTo(func() float32 { return now.Get().turn }, ui.Snappy), ui.NewAnimated(0, ui.Animation{})
	ui.Watch(refreshing.Get, func(on, _ bool) {
		spin.Jump(0)
		if on {
			spin.Play(turns(900*time.Millisecond), forever)
		}
	})
	root, held, last, pull := ui.Column().Style(s.Overflow(s.ClipY)), false, float32(0), float32(0)
	return root.Children(func() {
		body := ui.Column().Style(s.Background(s.Palette.Background), ui.LivePose(ui.AnimatedPose{Y: y}))
		body.OnPointer(func(e ui.PointerEvent) {
			if e.Button != 0 || refreshing.Peek() {
				held = false
				return
			}
			switch e.Kind {
			case ui.PointerPress:
				held, last, pull = true, e.Window.Y, 0
			case ui.PointerMove:
				if held {
					pull, last = max(pull+e.Window.Y-last, 0), e.Window.Y
					y.Jump(ui.Rubberband(pull, 0, 0, give()))
				}
			default:
				if held && ui.Rubberband(pull, 0, 0, give()) >= reach() {
					refreshing.Set(true)
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("PullRefresh", "refresh")
					// The caller may be done already.
					if !refreshing.Peek() {
						y.Set(0)
					}
				} else if held {
					y.Set(0)
				}
				held = false
			}
		}).Children(content)
		ui.Box().BaseStyle(s.Direction(s.Horizontal), centered, s.Gap(8)).
			Style(headerLook, s.Height(func() float32 { return max(y.Get(), 0) })).Children(func() {
			ui.Icon(func() *ui.SVG { return icon.Must(now.Get().glyph) }).ContentTransition(ui.ContentTransition{}).
				Style(s.Size(16, 16), ui.LivePose(func() s.Transform {
					if refreshing.Get() {
						return s.Transform{Rotate: spin.Get()}
					}
					return s.Transform{Rotate: turn.Get()}
				}))
			ui.Text(func() string { return now.Get().text }).Style(s.FontSize(kit.Rem(0.85)))
		})
	})
}
