package agent

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReasoningOptions tune a Reasoning panel.
type ReasoningOptions struct {
	// Took follows the thinking time; zero shows Title alone.
	Took func() time.Duration
	// Title is the plain header; Format words it with Took.
	Title, Format string
}

var (
	reasonHead = s.Of(across, s.Justify(s.Center), s.NoShrink(true), s.Gap(6), s.Padding(4, 8))
	reasonInk  = s.Of(hugged, muted, s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))
)

// Reasoning is a collapsible reasoning panel; height springs.
func Reasoning[B ui.StringValue](body B, open *ui.Signal[bool], o ReasoningOptions) ui.Element {
	const bad = "agent: Reasoning needs a body, open and a time not negative"
	if kit.IsNil(body) || open == nil {
		panic(bad)
	}
	if o.Took == nil {
		o.Took = always(time.Duration(0))
	}
	text := filledText(str(body), bad)
	took := valid(o.Took, func(d time.Duration) bool { return d >= 0 }, func(time.Duration) string { return bad })
	def(&o.Title, "Reasoning")
	def(&o.Format, "Thought for %ds")
	title := func() string {
		if d := took.Get(); d > 0 {
			return fmt.Sprintf(o.Format, int64((d+time.Second/2)/time.Second))
		}
		return o.Title
	}
	root := ui.Column().BaseStyle(s.Gap(8)).Style(filled)
	return root.Children(func() {
		head := kit.Press(ui.ButtonBase().BaseStyle(reasonHead).Style(reasonInk, rounded()).Label(title).Expanded(open))
		unfolds(root, head, open, "Reasoning").Children(func() {
			glyph("brain")
			ui.Text(title).Style(rem(0.9), kept)
			chevron(open, -90)
		})
		layout.Collapse(open, func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12), s.PaddingStart(12)).Style(filled).Children(func() {
				ui.Box().Style(s.Width(2), kept, s.Radius(1), s.Background(s.Palette.Border))
				note(text, 0.9).Style(flexible)
			})
		})
	})
}

// unfolds makes head turn root's open over; cue Toggle.
func unfolds(root, head ui.Element, open *ui.Signal[bool], component string) ui.Element {
	return head.OnClick(func() {
		open.Set(!open.Peek())
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log(component, "open", open.Peek())
	})
}

// chevron points down while open, else turned by closed degrees.
func chevron(open *ui.Signal[bool], closed float32) ui.Element {
	return glyph("chevron-down").Style(snappy, s.When(func() bool { return !open.Get() }, s.Rotate(closed)))
}
