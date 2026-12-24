package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A11y holds accessibility choices; TextSize runs 0 to 3.
type A11y struct {
	ReduceMotion, HighContrast bool
	TextSize                   int
}

// AccessibilityOptions word the card; Size takes the step number.
type AccessibilityOptions struct{ Title, Motion, MotionNote, Contrast, ContrastNote, Text, Size, Glyph, Sample string }

// Accessibility sets motion, contrast, and text size; cue Toggle.
func Accessibility(value *ui.Signal[A11y], o AccessibilityOptions) ui.Element {
	bad := fmt.Sprintf("account: Accessibility %q needs a value with text size 0..3", o.Title)
	if value == nil {
		panic(bad)
	}
	ui.Effect(func() {
		if n := value.Get().TextSize; n < 0 || n > 3 {
			panic(bad)
		}
	})
	def(&o.Title, "Accessibility")
	def(&o.Motion, "Reduce motion")
	def(&o.MotionNote, "Fewer animations across the app.")
	def(&o.Contrast, "High contrast")
	def(&o.ContrastNote, "Stronger borders and text.")
	def(&o.Text, "Text size")
	def(&o.Size, "Text size %d")
	def(&o.Glyph, "Aa")
	def(&o.Sample, "The quick brown fox jumps over the lazy dog.")
	root := card(s.Gap(12), s.Padding(20)).Role(ui.RoleGroup)
	edit := func(fn func(*A11y)) {
		v := value.Peek()
		fn(&v)
		value.Set(v)
		root.SetChanged()
		sound.Play(sound.Toggle)
	}
	return root.Children(func() {
		head("accessibility", o.Title, "")
		for k, line := range []struct {
			title, note, mark string
			of                func(*A11y) *bool
		}{
			{o.Motion, o.MotionNote, "move", func(v *A11y) *bool { return &v.ReduceMotion }},
			{o.Contrast, o.ContrastNote, "contrast", func(v *A11y) *bool { return &v.HighContrast }},
		} {
			on := func() bool {
				v := value.Get()
				return *line.of(&v)
			}
			switchRow(always(line.title), always(line.note), always(line.mark), on, s.Padding(8, 0)).OnClick(func() {
				edit(func(v *A11y) { *line.of(v) = !*line.of(v) })
				kit.Log("Accessibility", "toggled", "row", k, "on", ui.Untrack(on))
			})
		}
		ui.Column().BaseStyle(s.Gap(8), s.Padding(12, 0, 0, 0)).
			Style(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Text(o.Text).Style(size(0.85), bold)
			ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Role(ui.RoleRadioGroup).Label(o.Text).Children(func() {
				for i := range 4 {
					on := func() bool { return value.Get().TextSize == i }
					b := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Height(44)).Role(ui.RoleRadio).Label(fmt.Sprintf(o.Size, i+1)).
						Checked(on).Style(share, rounded(1), muted, plain, edged,
						s.Checked(s.Background(s.Palette.Accent.Alpha(0.08)), s.TextColor(s.Palette.Accent))))
					b.OnClick(func() {
						if value.Peek().TextSize == i {
							return
						}
						edit(func(v *A11y) { v.TextSize = i })
						kit.Log("Accessibility", "size", "step", i)
					}).Children(func() { ui.Text(o.Glyph).Style(size(0.75+0.2*float32(i)), bold, kept) })
				}
			})
			c := ui.Current()
			grown := ui.AnimateTo(func() float32 { return c.Theme().Rem(0.8 + 0.15*float32(value.Get().TextSize)) }, ui.Smooth)
			ui.Text(o.Sample).Style(filled, s.FontSize(grown.Get))
		})
	})
}
