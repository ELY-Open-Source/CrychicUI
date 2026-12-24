package desktop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProgressWindowOptions word the window; Count formats done of total.
type ProgressWindowOptions struct {
	// Detail follows; nil or empty shows none.
	Detail                    func() string
	Count, Cancel, Done, Icon string
}

var (
	progressBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(12), s.Padding(16))
	cancelBase   = s.Of(middle, s.Padding(4, 12))
	outlined     = s.Of(pill, edged, surfaces(s.Palette.Background, s.Palette.SurfaceHover))
)

// ProgressWindow shows a task's progress with a cancel; cue Tap.
func ProgressWindow[T ui.StringValue, D, N ui.FloatValue](title T, done D, total N, onCancel func(), o ProgressWindowOptions) ui.Element {
	def(&o.Count, "%d of %d items")
	def(&o.Cancel, "Cancel")
	def(&o.Done, "Done")
	def(&o.Icon, "download")
	name, some, all := words(title), whole(done), whole(total)
	if blank(ui.Untrack(name)) {
		panic(progressFault(ui.Untrack(name), ui.Untrack(some), ui.Untrack(all)))
	}
	needs("ProgressWindow", "onCancel", onCancel)
	at := ui.NewMemo(func() [2]int {
		n, of := some(), all()
		if of <= 0 || n < 0 || n > of {
			panic(progressFault(name(), n, of))
		}
		return [2]int{n, of}
	})
	at.Peek()
	finished := ui.NewMemo(func() bool { return at.Get()[0] == at.Get()[1] })
	detail, label := optional(o.Detail), pick(finished.Get, o.Done, o.Cancel)
	return window().Role(ui.RoleGroup).Children(func() {
		titleBar(name, always(true))
		ui.Box().BaseStyle(progressBase).Style(filled).Children(func() {
			ui.Show(finished, func() { progressMark("check", s.Palette.Success) }, func() { progressMark(o.Icon, s.Palette.Accent) })
			ui.Column().BaseStyle(s.Gap(8)).Style(rest).Children(func() {
				ui.Text(name).Style(rem(0.86), bold, fullLine)
				kit.Muted(detail).Style(rem(0.74), fullLine).Hidden(func() bool { return detail() == "" })
				progressBar(func() float32 { return float32(at.Get()[0]) / float32(at.Get()[1]) }, finished.Get)
				ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
					kit.Numeric(func() string { return fmt.Sprintf(o.Count, at.Get()[0], at.Get()[1]) }).Style(rem(0.74), muted, restLine)
					cancel := kit.Press(ui.ButtonBase().BaseStyle(cancelBase).Label(label).Style(kept, outlined))
					cancel.OnClick(func() {
						sound.Play(sound.Tap)
						kit.Log("ProgressWindow", "closed", "finished", finished.Peek())
						onCancel()
					}).Children(func() {
						ui.Text(label).ContentTransition(fades).BaseStyle(s.MaxWidth(120)).Style(rem(0.76), bold, hugging)
					})
				})
			})
		})
	})
}

func progressFault(title string, done, total int) string {
	return fmt.Sprintf("desktop: ProgressWindow %q needs 0 <= done <= total and total > 0, got %d of %d", title, done, total)
}

func progressMark(mark string, ink s.Color) {
	kit.Arrive(tile(mark, ink, 10), kit.From{Scale: 0.7, Fade: 1}, 0)
}

// progressBar fills to share, turning green once finished.
func progressBar(share func() float32, finished func() bool) {
	fill := ui.AnimateTo(share, ui.Smooth)
	ink := ui.AnimateColorTo(pick(finished, s.Palette.Success, s.Palette.Accent), ui.Snappy)
	track := ui.Box().BaseStyle(s.Height(6)).Style(filled, pill, bar)
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		if v := fill.Peek(); v > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * v, H: r.H}, ink.Peek(), r.H/2)
		}
	})
	repaint(track, func() { fill.Get(); ink.Get() })
}
