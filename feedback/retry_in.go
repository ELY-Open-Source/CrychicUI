package feedback

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RetryInOptions tune a RetryIn.
type RetryInOptions struct {
	// Wait writes seconds left; "Retry in %d s".
	Wait string
	// Retry labels the enabled button; "Retry" when empty.
	Retry string
}

// waitLook is a disabled look: dim, still under the pointer.
var waitLook = s.Of(s.Opacity(0.5), s.Hover(s.Background(s.Palette.Surface)), s.Pressed(s.Scale(1)))

// RetryIn counts down whole seconds, then enables Retry.
func RetryIn(at func() time.Time, onRetry func(), o RetryInOptions) ui.Element {
	def(&o.Wait, "Retry in %d s")
	def(&o.Retry, "Retry")
	needed("RetryIn", o.Retry, "at", at)
	needed("RetryIn", o.Retry, "onRetry", onRetry)
	left := countdown(ui.NewMemo(at))
	text := func() string {
		if n := left.Get(); n > 0 {
			return fmt.Sprintf(o.Wait, n)
		}
		return o.Retry
	}
	waiting := func() bool { return left.Get() > 0 }
	b := ui.ButtonBase().BaseStyle(buttonBase).Style(plainLook, s.Radius(kit.Radius(1))).Label(text)
	// Disabled would drop the focus for good.
	return kit.Press(b).Style(s.When(waiting, waitLook)).AccessDisabled(waiting).OnClick(func() {
		if left.Peek() > 0 {
			return
		}
		sound.Play(sound.Tap)
		kit.Log("RetryIn", "retry")
		onRetry()
	}).Children(func() { kit.Numeric(text) })
}
