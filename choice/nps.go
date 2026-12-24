package choice

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	npsRow  = s.Of(s.Direction(s.Horizontal), s.NoShrink(true), s.Gap(4))
	npsBase = s.Of(center, s.Size(32, 32))
	npsLow  = npsLook(s.Palette.Danger)
	npsMid  = npsLook(s.Palette.Warning)
	npsHigh = npsLook(s.Palette.Success)
)

// npsLook is a score cell in its band's color.
func npsLook(band s.Color) s.Attr {
	return s.Of(s.BorderWidth(1), s.Background(band.Alpha(0.08)), s.BorderColor(band.Alpha(0.35)), s.TextColor(s.Palette.Text),
		s.Hover(s.Background(band.Alpha(0.18))),
		s.Checked(s.Background(band), s.BorderColor(band), s.TextColor(s.Palette.AccentText)))
}

// NPSOptions tune an NPS.
type NPSOptions struct {
	// Low and High caption the ends; "Not likely", "Very likely".
	Low, High string
}

// NPS is a 0 to 10 scale; -1 is unanswered.
func NPS(label string, score *ui.Signal[int], o NPSOptions) ui.Element {
	within("NPS needs a label and a score from -1 to 10", label, score, -1, 10)
	if o.Low == "" {
		o.Low = "Not likely"
	}
	if o.High == "" {
		o.High = "Very likely"
	}
	root := ui.Column().BaseStyle(s.Gap(6), s.AlignSelf(s.Start))
	return root.Children(func() {
		picker(func() {
			root.SetChanged()
			kit.Log("NPS", "scored", "score", score.Peek())
		}, func(heard func(ui.Element) ui.Element) {
			for i := range 11 {
				look := npsHigh
				switch {
				case i <= 6:
					look = npsLow
				case i <= 8:
					look = npsMid
				}
				n := strconv.Itoa(i)
				cell := heard(ui.RadioBase(score, i)).Label(n).BaseStyle(npsBase).Style(look, s.Radius(kit.Radius(1)))
				kit.Press(cell).Children(func() { ui.Text(n) })
			}
		}).Label(label).BaseStyle(npsRow)
		ui.Row().Children(func() {
			kit.Muted(o.Low).Style(s.FontSize(kit.Rem(0.8)))
			ui.Spacer()
			kit.Muted(o.High).Style(s.FontSize(kit.Rem(0.8)))
		})
	})
}
