package input

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VerifyFieldOptions tune a VerifyField.
type VerifyFieldOptions struct {
	// Placeholder, Send and Resend are copy; Countdown defaults to 3s.
	Placeholder, Send, Resend string
	Countdown                 time.Duration
}

// VerifyField has a send button with a countdown.
func VerifyField(label string, code *ui.Signal[string], o VerifyFieldOptions) ui.Element {
	if code == nil {
		panic("input: VerifyField needs a code")
	}
	def(&o.Send, "Send code")
	def(&o.Resend, "Resend in")
	if o.Countdown == 0 {
		o.Countdown = 3 * time.Second
	}
	if o.Countdown < 0 {
		panic("input: VerifyField countdown must be positive")
	}
	c := ui.Current()
	// left counts the seconds until another send.
	left := ui.NewSignal(0)
	var due time.Time
	cancel := func() {}
	ui.OnCleanup(func() { cancel() })
	var count func()
	count = func() {
		rest := due.Sub(c.Now())
		left.Set(max(0, int(math.Ceil(rest.Seconds()))))
		if rest > 0 {
			next := rest % time.Second
			if next == 0 {
				next = time.Second
			}
			cancel = c.After(next, count)
		}
	}
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			in := themed(code, o.Placeholder)
			in.LabelledBy(name).Style(s.Grow(1))
			forward(root, in.Element)
			text := func() string {
				if left.Get() > 0 {
					return fmt.Sprintf("%s %ds", o.Resend, left.Get())
				}
				return o.Send
			}
			send := ui.ButtonBase().Label(text).BaseStyle(buttonBase, fieldPad).Disabled(func() bool { return left.Get() > 0 })
			kit.Press(send).Style(s.Radius(kit.Radius(1)), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), resizing)
			kit.OnClick(send, sound.Send, func() {
				if send.Focused() {
					in.Focus() // Send turns off under the focus
				}
				due = c.Now().Add(o.Countdown)
				count()
				root.SetChanged()
				kit.Log("VerifyField", "sent")
			}).Children(func() {
				ui.Text(text).Style(s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
		})
	})
}
