package feedback

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepCountOptions tune a StepCount.
type StepCountOptions struct {
	// Format writes step and total; "Step %d of %d".
	Format string
}

// StepCount is "Step 2 of 5" over a filling bar.
func StepCount(step func() int, total int, o StepCountOptions) ui.Element {
	const text = "feedback: StepCount needs 0 <= step <= total, total >= 1"
	if total < 1 {
		panic(text)
	}
	needed("StepCount", "", "step", step)
	def(&o.Format, "Step %d of %d")
	at := upTo(step, total, text)
	line := func() string { return fmt.Sprintf(o.Format, at.Get(), total) }
	return ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() {
		kit.Numeric(line).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(kit.Rem(0.85)))
		ProgressBar(line, func() float64 { return float64(at.Get()) / float64(total) })
	})
}
