package code

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StackTraceOptions word the toggle, "%d" taking the count.
type StackTraceOptions struct {
	More, Less string
}

var (
	traceHead   = s.Of(flush, s.Gap(8), s.Padding(10, 12))
	traceRow    = s.Of(across, s.Gap(8), s.Padding(4, 12))
	traceBody   = s.Of(down, s.Padding(4, 0))
	traceToggle = s.Of(down, s.Padding(6, 12))
	dangerWash  = s.Background(s.Palette.Danger.Alpha(0.08))
	fold        = s.Of(ui.Animate(&ui.Transition{Animation: ui.Snappy, Size: true, Opacity: true}),
		s.Enter(s.Collapse(true), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)))
)

// StackTrace shows an error over frames; open shows library frames.
func StackTrace(message string, list []StackFrame, open *ui.Signal[bool], o StackTraceOptions) ui.Element {
	if message == "" || len(list) == 0 || open == nil {
		panic(fmt.Sprintf("code: StackTrace %q needs a message, frames and open", message))
	}
	frames("StackTrace", list)
	kit.Unique(list, frameID, fmt.Sprintf("code: StackTrace %q", message))
	def(&o.More, "Show %d library frames")
	def(&o.Less, "Hide library frames")
	// Closed, app frames show; without any, the first does.
	app := slices.ContainsFunc(list, func(f StackFrame) bool { return f.App })
	var closed []StackFrame
	for i, f := range list {
		if f.App || !app && i == 0 {
			closed = append(closed, f)
		}
	}
	hidden := len(list) - len(closed)
	never := func() bool { return false }
	root := ui.Column().Style(surface, rounded()).Role(ui.RoleGroup).Label(message)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		ui.Row().BaseStyle(traceHead).Style(fill, dangerWash, under).Children(func() {
			ui.Icon(iconXCircle).Style(square(16), s.TextColor(s.Palette.Danger))
			ui.Text(message).Style(mono, bold, grows, s.TextColor(s.Palette.Danger), font(0.8))
		})
		ui.Column().BaseStyle(traceBody).Style(fill).Children(func() {
			arrive := kit.Stagger()
			ui.For(func() []StackFrame {
				if open.Get() {
					return list
				}
				return closed
			}, frameID, func(f StackFrame) {
				ui.Column().Style(fill, clip, fold).Children(func() {
					arrive(ui.Row().BaseStyle(traceRow).Style(fill)).Children(func() {
						dot := s.Palette.Border
						if f.App {
							dot = s.Palette.Accent
						}
						ui.Box().BaseStyle(square(6)).Style(pill, s.Background(dot))
						frameText(f, never)
					})
				})
			})
		})
		if hidden == 0 {
			return
		}
		label := func() string {
			if open.Get() {
				return o.Less
			}
			return fmt.Sprintf(o.More, hidden)
		}
		toggle := kit.Press(ui.ButtonBase().Label(label)).BaseStyle(traceToggle).
			Style(fill, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border), s.Hover(hot))
		kit.OnClick(toggle, sound.Toggle, func() {
			open.Set(!open.Peek())
			root.SetChanged()
			kit.Log("StackTrace", "open", open.Peek(), "frames", len(list))
		}).Children(func() {
			ui.Row().BaseStyle(sideFace).Children(func() {
				ui.Icon(iconChevron).Style(square(14), muted, snappy, s.When(open.Get, s.Rotate(90)))
				kit.Muted(label).Style(fixed, font(0.8))
			})
		})
	})
}

// splitFunc cuts "net/http.(*conn).serve" after its package.
func splitFunc(fn string) (pkg, name string) {
	slash := strings.LastIndex(fn, "/") + 1
	if dot := strings.Index(fn[slash:], "."); dot >= 0 {
		return fn[:slash+dot+1], fn[slash+dot+1:]
	}
	return "", fn
}
