package button

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// CopyButtonOptions tune a CopyButton.
type CopyButtonOptions struct {
	// OnCopy runs once the text is on the clipboard.
	OnCopy func()
}

// CopyButton writes text and briefly shows a check.
func CopyButton[L, T ui.StringValue](label L, text T, o CopyButtonOptions) ui.Element {
	b := textBase("CopyButton", label).Style(surface)
	needs("CopyButton", label, "text", text)
	c, read := ui.Current(), str(text)
	copied, stop := ui.NewSignal(false), func() {}
	ui.OnCleanup(func() { stop() })
	return kit.OnClick(b, sound.Pop, func() {
		c.WriteClipboard(read())
		copied.Set(true)
		stop()
		stop = c.After(2*time.Second, func() { copied.Set(false) })
		kit.Log("CopyButton", "copied")
		if o.OnCopy != nil {
			o.OnCopy()
		}
	}).Children(func() {
		swapping(pick(copied, "check", "copy"))
		words(label)
	})
}
