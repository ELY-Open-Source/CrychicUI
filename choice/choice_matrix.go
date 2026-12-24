package choice

import (
	"maps"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	matrixRow  = s.Of(across, s.Padding(4, 0))
	matrixHead = s.Of(across, s.Padding(8, 0))
	matrixCell = s.Of(center, s.Size(88, 32))
)

// ChoiceMatrix is radio rows; selected maps rows to columns.
func ChoiceMatrix[R, C ui.ListValue[string]](rows R, columns C, selected *ui.Signal[map[string]string]) ui.Element {
	names, cols := options("ChoiceMatrix", rows), options("ChoiceMatrix", columns)
	if selected == nil {
		panic("choice: ChoiceMatrix needs one answer per row")
	}
	needs(func() bool {
		for row, col := range selected.Get() {
			if !slices.Contains(names(), row) || !slices.Contains(cols(), col) {
				return false
			}
		}
		return true
	}, "ChoiceMatrix answer out of range")
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(1)).Dividers(s.Rule{Width: 1, Color: s.Palette.Border})
	return root.Children(func() {
		ui.Box().BaseStyle(matrixHead).Children(func() {
			ui.Spacer()
			ui.For(cols, same, func(col string) {
				kit.Muted(col).BaseStyle(s.Width(88)).Style(s.FontSize(kit.Rem(0.85)), s.TextAlign(s.Center), s.NoShrink(true))
			})
		})
		ui.For(names, same, func(row string) {
			ui.Box().BaseStyle(matrixRow).Children(func() {
				ui.Text(row).Style(s.Grow(1))
				matrixRadios(root, row, cols, selected)
			})
		})
	})
}

// matrixRadios are the answers of one row.
func matrixRadios(root ui.Element, row string, cols func() []string, selected *ui.Signal[map[string]string]) {
	// Tab finds the chosen radio only through its own signal.
	answer := ui.NewSignal("")
	ui.Watch(func() string { return selected.Get()[row] }, func(col, _ string) { answer.Set(col) })
	ui.RadioGroup(func() {
		ui.For(cols, same, func(col string) {
			radio := ui.RadioBase(answer, col).Label(col).Group().BaseStyle(matrixCell).
				Style(s.Radius(kit.Radius(1)), s.Hover(s.Background(s.Palette.SurfaceHover)))
			edited(radio, sound.Select, func() {
				next := maps.Clone(selected.Peek())
				if next == nil {
					next = map[string]string{}
				}
				next[row] = col
				selected.Set(next)
				root.SetChanged()
				// The caller may have refused it.
				answer.Set(selected.Peek()[row])
				kit.Log("ChoiceMatrix", "answered", "row", row, "column", col)
			}).Children(func() { dot(func() bool { return answer.Get() == col }) })
		})
	}).Label(row).BaseStyle(s.Direction(s.Horizontal), s.NoShrink(true), s.Gap(8))
}
