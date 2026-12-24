package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	answerBase = s.Of(line, s.Padding(6, 20))
	yesLook    = answerLook(s.Palette.Success)
	noLook     = answerLook(s.Palette.Danger)
)

// answerLook is an answer that takes its tint when chosen.
func answerLook(tint s.Color) s.Attr {
	return s.Of(s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.Background(tint.Alpha(0.16)), s.TextColor(tint)))
}

// YesNoOptions tune a YesNo.
type YesNoOptions struct {
	// Yes and No label the buttons; "Yes", "No".
	Yes, No string
}

// YesNo is joined buttons; -1 unanswered, 0 no, 1 yes.
func YesNo(label string, value *ui.Signal[int], o YesNoOptions) ui.Element {
	within("YesNo needs a label and a value from -1 to 1", label, value, -1, 1)
	if o.Yes == "" {
		o.Yes = "Yes"
	}
	if o.No == "" {
		o.No = "No"
	}
	return picker(func() { kit.Log("YesNo", "answered", "value", value.Peek()) }, func(heard func(ui.Element) ui.Element) {
		for _, v := range []int{1, 0} {
			name, look := o.Yes, yesLook
			if v == 0 {
				name, look = o.No, noLook
			}
			b := heard(ui.RadioBase(value, v)).Label(name).BaseStyle(answerBase).Style(look, s.Radius(corner(-0.5, 0)))
			kit.Press(b).Children(func() { ui.Text(name).Style(bold) })
		}
	}).Label(label).BaseStyle(segmentTrack).Style(trackLook, s.Radius(kit.Radius(1)))
}
