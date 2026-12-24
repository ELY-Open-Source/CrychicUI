package button

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConfirmButtonOptions tune a ConfirmButton.
type ConfirmButtonOptions struct {
	// Prompt labels the armed state.
	Prompt string
}

var alarmed = s.Of(s.Background(s.Palette.Danger), s.TextColor(s.Palette.AccentText))

// ConfirmButton arms once, then confirms within three seconds.
func ConfirmButton[L ui.StringValue](label L, onConfirm func(), o ConfirmButtonOptions) ui.Element {
	needsLabel("ConfirmButton", label)
	needs("ConfirmButton", label, "onConfirm", onConfirm)
	if o.Prompt == "" {
		o.Prompt = "Sure?"
	}
	c, read := ui.Current(), str(label)
	armed, stop := ui.NewSignal(false), func() {}
	ui.OnCleanup(func() { stop() })
	text := func() string {
		if armed.Get() {
			return o.Prompt
		}
		return read()
	}
	b := textBase("ConfirmButton", text).Style(surface, s.TextColor(s.Palette.Text), s.When(armed, alarmed), relabeling)
	return b.OnClick(func() {
		stop()
		if armed.Peek() {
			armed.Set(false)
			sound.Play(sound.Delete)
			kit.Log("ConfirmButton", "confirmed")
			onConfirm()
			return
		}
		armed.Set(true)
		sound.Play(sound.Warning)
		kit.Log("ConfirmButton", "armed")
		stop = c.After(3*time.Second, func() {
			armed.Set(false)
			kit.Log("ConfirmButton", "disarmed")
		})
	}).Children(func() { words(text).ContentTransition(ui.ContentTransition{}) })
}
