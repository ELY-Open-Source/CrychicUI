package content

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PrintBarOptions word the actions.
type PrintBarOptions struct {
	Print, Share, Copied string
	// OnCopy runs once the link is copied.
	OnCopy func()
}

var printBase = s.Of(across, s.Gap(6), s.Padding(6, 12))

// PrintBar offers print and copy-link actions; cue Tap.
func PrintBar[V ui.StringValue](link V, onPrint func(), o PrintBarOptions) ui.Element {
	def(&o.Print, "Print")
	def(&o.Share, "Copy link")
	def(&o.Copied, "Link copied")
	if onPrint == nil {
		panic("content: PrintBar requires non-nil onPrint")
	}
	read := str(link)
	now := ui.NewMemo(func() string {
		v := read()
		if blank(v) {
			panic(fmt.Sprintf("content: PrintBar %q needs a link", o.Share))
		}
		return v
	})
	c, held, stop := ui.Current(), ui.NewSignal(""), func() {}
	ui.OnCleanup(func() { stop() })
	copied := func() bool { return held.Get() == now.Get() }
	pick := func(yes, no string) func() string {
		return func() string {
			if copied() {
				return yes
			}
			return no
		}
	}
	action := func(label string) ui.Element {
		return kit.Press(ui.ButtonBase().BaseStyle(printBase).Style(kept, pill, quietLook).Label(label))
	}
	words := s.Of(bold, kept, line)
	root := ui.Box().BaseStyle(across, wraps, s.Gap(8)).Role(ui.RoleToolbar)
	return kit.Arrive(root, noted, 0).Children(func() {
		kit.OnClick(action(o.Print), sound.Tap, func() {
			kit.Log("PrintBar", "print")
			onPrint()
		}).Children(func() {
			glyph("printer", 14)
			say(o.Print, 0.8, words).BaseStyle(s.MaxWidth(144))
		})
		kit.OnClick(action(o.Share), sound.Tap, func() {
			c.WriteClipboard(now.Peek())
			held.Set(now.Peek())
			stop()
			stop = c.After(2*time.Second, func() { held.Set("") })
			kit.Log("PrintBar", "copied")
			if o.OnCopy != nil {
				o.OnCopy()
			}
		}).Children(func() {
			done := s.When(copied, s.TextColor(s.Palette.Success))
			glyphOf(pick("check", "link"), 14).ContentTransition(ui.ContentTransition{}).Style(done)
			say(pick(o.Copied, o.Share), 0.8, words, done).BaseStyle(s.MaxWidth(144)).ContentTransition(ui.ContentTransition{})
		})
	})
}
