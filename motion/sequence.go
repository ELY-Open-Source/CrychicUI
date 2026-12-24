package motion

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SequenceOptions tune a Sequence.
type SequenceOptions struct {
	// Action labels the button; "Continue" when empty.
	Action string
	// OnAction hears the button's clicks.
	OnAction func()
}

// Sequence brings in title, body, action in turn; run replays.
func Sequence[T, B ui.StringValue](run func() uint64, title T, body B, o SequenceOptions) ui.Element {
	const want = "motion: Sequence needs a title and a body"
	head, rest := words(title, want), words(body, want)
	if o.Action == "" {
		o.Action = "Continue"
	}
	tl := ui.NewTimeline(ui.TimelineOptions{})
	in := ui.Tween{From: 0, To: 1, Duration: 240 * time.Millisecond}
	a := tl.Tween(in)
	b := tl.Tween(in, ui.AfterPrevious(-120*time.Millisecond))
	e := tl.Tween(in, ui.AfterPrevious(-120*time.Millisecond))
	onChange("Sequence", run, func(uint64) { tl.Restart() })
	rise := kit.Space(3)
	return kit.Card().BaseStyle(s.Padding(16), s.Gap(8), s.Align(s.Start)).Children(func() {
		ui.Text(head).Style(bold, s.FontSize(kit.Rem(1.25)), rising(a.Get, rise))
		kit.Muted(rest).Style(rising(b.Get, rise))
		kit.OnClick(ui.Button(o.Action).Style(rising(e.Get, rise)), sound.Tap, func() {
			kit.Log("Sequence", "action")
			if o.OnAction != nil {
				o.OnAction()
			}
		})
	})
}
