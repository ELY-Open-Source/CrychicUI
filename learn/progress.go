package learn

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Module is a course module with lessons done of total.
type Module struct {
	ID, Title   string
	Done, Total int
}

// ProgressOptions word the card; Count takes done and total.
type ProgressOptions struct{ Title, Count, Lessons string }

var progressHead = s.Of(across, s.Gap(16), s.Padding(16))

// Progress shows course progress overall and by module.
func Progress[V ui.ListValue[Module]](modules V, o ProgressOptions) ui.Element {
	def(&o.Title, "Course progress")
	bad := fmt.Sprintf("learn: Progress %q needs modules", o.Title)
	read := kit.List[Module](modules)
	if read == nil {
		panic(bad)
	}
	parts := listed(fmt.Sprintf("learn: Progress %q", o.Title), read, func(m Module) string { return m.ID }, func(all []Module) {
		if len(all) == 0 {
			panic(bad)
		}
		total := 0
		for _, m := range all {
			if m.Total < 1 || m.Done < 0 || m.Done > m.Total || m.Total > math.MaxInt-total {
				panic(fmt.Sprintf("learn: Progress module %q needs 0 <= done <= total and a total that fits", m.Title))
			}
			total += m.Total
		}
		unique("Progress", column(all, func(m Module) string { return m.Title }))
	})
	def(&o.Count, "%d of %d")
	def(&o.Lessons, "%s lessons done")
	sum := func() (done, total int) {
		for _, m := range parts.all.Get() {
			done, total = done+m.Done, total+m.Total
		}
		return done, total
	}
	// current is the first module not done, else their count.
	current := func() int {
		for i, m := range parts.all.Get() {
			if m.Done < m.Total {
				return i
			}
		}
		return len(parts.all.Get())
	}
	return card().Role(ui.RoleList).Label(o.Title).Children(func() {
		ui.Box().BaseStyle(progressHead).Style(filled, s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			dial(20, func() float64 {
				done, total := sum()
				return float64(done) / float64(total)
			}, either(func() bool { done, total := sum(); return done == total }, s.Palette.Success, s.Palette.Accent), func() {
				ui.Text(func() string { return fmt.Sprintf("%d%%", percent(sum())) }).Style(bold, kept)
			}).Label(o.Title)
			ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
				ui.Text(o.Title).Style(rem(0.95), bold, fullLine)
				kit.Muted(func() string {
					done, total := sum()
					return fmt.Sprintf(o.Lessons, fmt.Sprintf(o.Count, done, total))
				}).Style(rem(0.76), filled, s.MinWidth(0))
			})
		})
		ui.Column().BaseStyle(s.Gap(10), s.Padding(12, 16, 16, 16)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			parts.each(func(_ string, module func() Module, at func() int) {
				arrive(ui.Box().BaseStyle(across, s.Gap(12)).Style(filled)).
					Children(func() { moduleRow(module, at, current, o.Count) })
			})
		})
	})
}

// moduleRow is a module's badge, title, count and bar.
func moduleRow(module func() Module, at, current func() int, count string) {
	full := func() bool { return module().Done == module().Total }
	ink := func() s.Color {
		switch {
		case full():
			return s.Palette.Success
		case at() == current():
			return s.Palette.Accent
		}
		return s.Palette.TextMuted
	}
	disc(7).Style(s.Background(faint(ink, 0.14)), s.TextColor(ink)).Children(func() {
		ui.Show(full, func() { kit.Arrive(glyph("check", 14), kit.From{Scale: 0.4, Fade: 1}, 0) }, func() {
			ui.Text(func() string { return fmt.Sprint(at() + 1) }).Style(rem(0.72), bold, kept)
		})
	})
	ui.Column().BaseStyle(s.Gap(5)).Style(flexible).Children(func() {
		title := func() string { return module().Title }
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			ui.Text(title).Style(rem(0.82), bold, restLine, s.When(func() bool { return at() > current() }, muted))
			kit.Muted(func() string { return fmt.Sprintf(count, module().Done, module().Total) }).BaseStyle(s.MaxWidth(120)).
				Style(s.Font("monospace"), rem(0.7), kept, s.SingleLine(true))
		})
		meter(title, func() float64 { return float64(module().Done) / float64(module().Total) }, ink)
	})
}
