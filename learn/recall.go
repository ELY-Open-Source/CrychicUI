package learn

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RecallOptions word the prompt and the four grades.
type RecallOptions struct {
	Prompt string
	Grades [4]string
}

var (
	recallInks = [4]s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.Accent, s.Palette.Success}
	recallBase = s.Of(centered, s.Gap(2), s.Padding(10, 4))
)

// Recall grades how well a card was remembered; cue Select.
func Recall(due func() [4]string, grade *ui.Signal[int], o RecallOptions) ui.Element {
	const bad = "learn: Recall needs a grade of -1 to 3"
	if grade == nil {
		panic(bad)
	}
	picked := ui.NewMemo(func() int {
		at := grade.Get()
		if at < -1 || at > 3 {
			panic(bad)
		}
		return at
	})
	times := ui.NewMemo(func() (all [4]string) {
		if due != nil {
			all = due()
		}
		if slices.ContainsFunc(all[:], blank) {
			panic(fmt.Sprintf("learn: Recall needs a next-review time for each grade, got %q", all))
		}
		return all
	})
	def(&o.Prompt, "How well did you remember?")
	for i, g := range [...]string{"Again", "Hard", "Good", "Easy"} {
		def(&o.Grades[i], g)
	}
	root := card(stackBase).Role(ui.RoleGroup)
	return root.Children(func() {
		kit.Muted(o.Prompt).Style(rem(0.82), filled, middle)
		ui.Row().Style(filled, s.Gap(kit.Space(2))).Role(ui.RoleRadioGroup).Label(o.Prompt).Children(func() {
			arrive := kit.Stagger()
			for i, name := range o.Grades {
				ink, on := recallInks[i], func() bool { return picked.Get() == i }
				b := kit.Press(ui.ButtonBase().BaseStyle(recallBase).Style(flexible, s.Basis(0), s.Radius(kit.Radius(1)),
					s.Background(ink.Alpha(0.1)), s.TextColor(ink), s.Hover(s.Background(ink.Alpha(0.2))),
					s.Checked(s.Background(ink), s.TextColor(s.Palette.AccentText)))).
					Role(ui.RoleRadio).Label(name).Checked(on)
				b.OnClick(func() {
					if grade.Peek() == i {
						return
					}
					grade.Set(i)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Recall", "graded", "grade", i)
				})
				arrive(b).Children(func() {
					ui.Text(name).Style(rem(0.84), bold, fullLine, middle)
					ui.Text(func() string { return times.Get()[i] }).
						Style(rem(0.66), fullLine, middle, s.TextColor(either(on, s.Palette.AccentText, s.Palette.TextMuted)))
				})
			}
		})
	})
}
