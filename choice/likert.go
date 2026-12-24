package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	likertRow  = s.Of(s.Direction(s.Horizontal), s.Align(s.Start), s.NoShrink(true), s.Gap(4))
	likertBase = s.Of(stacked, s.Align(s.Center), s.Gap(6), s.Padding(8, 4))
	likertLook = s.Of(quickly, s.Grow(1), s.Basis(0), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.Background(s.Palette.Accent.Alpha(0.08))))
)

// LikertOptions tune a Likert.
type LikertOptions struct {
	// Labels run disagree to agree; five English steps.
	Labels []string
}

// Likert is a disagree to agree scale; -1 is unanswered.
func Likert(statement string, value *ui.Signal[int], o LikertOptions) ui.Element {
	if len(o.Labels) == 0 {
		o.Labels = []string{"Strongly disagree", "Disagree", "Neutral", "Agree", "Strongly agree"}
	}
	distinct("Likert", o.Labels)
	within("Likert needs a statement and a value from -1 to len(Labels)-1", statement, value, -1, len(o.Labels)-1)
	root := ui.Column().BaseStyle(s.Gap(8)).Style(s.Width(s.Fill))
	return root.Children(func() {
		ui.Text(statement).Style(bold)
		picker(func() {
			root.SetChanged()
			kit.Log("Likert", "answered", "value", value.Peek())
		}, func(heard func(ui.Element) ui.Element) {
			for i, name := range o.Labels {
				b := heard(ui.RadioBase(value, i)).Label(name).Group().BaseStyle(likertBase).Style(likertLook, s.Radius(kit.Radius(1)))
				b.Children(func() {
					dot(func() bool { return value.Get() == i })
					ui.Text(name).Style(s.FontSize(kit.Rem(0.85)), s.TextAlign(s.Center))
				})
			}
		}).Label(statement).BaseStyle(likertRow).Style(s.Width(s.Fill))
	})
}
