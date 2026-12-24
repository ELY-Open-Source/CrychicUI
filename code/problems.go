package code

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Severity is a problem's level.
type Severity uint8

// Problem severities.
const (
	ProbError Severity = iota
	ProbWarning
	severityCount
)

// Problem is one error or warning.
type Problem struct {
	ID       string
	Severity Severity
	File     string
	Line     int
	Message  string
}

func problemID(p Problem) string { return p.ID }

// ProblemsOptions word a line, "%d" taking the number.
type ProblemsOptions struct {
	Line string
}

var (
	problemsHead = s.Of(across, s.Gap(12), s.Padding(10, 12))
	tallyBase    = s.Of(across, s.Gap(4))
	groupHead    = s.Of(across, s.Gap(6), s.Padding(6, 8, 2, 8))
	groupCount   = s.Padding(0, 6)
	problemPad   = s.Of(down, s.Padding(5, 8, 5, 24))
)

// Problems lists errors and warnings by file under their tallies.
func Problems[V ui.ListValue[Problem]](label string, problems V, selected *ui.Signal[string], o ProblemsOptions) ui.Element {
	bad := fmt.Sprintf("code: Problems %q needs a label, problems and a choice or -1", label)
	read := kit.List[Problem](problems)
	if label == "" || read == nil || selected == nil {
		panic(bad)
	}
	items := func() []Problem {
		now := read()
		if len(now) == 0 {
			panic(bad)
		}
		for _, p := range now {
			if p.Severity >= severityCount || p.File == "" || p.Line < 1 || p.Message == "" {
				panic(fmt.Sprintf("code: Problems %q needs a severity, a file, a line and a message", label))
			}
		}
		kit.Unique(now, problemID, fmt.Sprintf("code: Problems %q", label))
		return now
	}
	oneOf(bad, items, problemID, selected, true)
	def(&o.Line, "Ln %d")
	of := func(file string) []Problem {
		return slices.DeleteFunc(slices.Clone(items()), func(p Problem) bool { return p.File != file })
	}
	files := func() []string {
		var order []string
		for _, p := range items() {
			if !slices.Contains(order, p.File) {
				order = append(order, p.File)
			}
		}
		return order
	}
	tally := func(glyph string, ink s.Color, sev Severity) {
		ui.Row().BaseStyle(tallyBase).Style(s.TextColor(ink)).Children(func() {
			ui.Icon(svg(glyph)).Style(square(14))
			kit.Numeric(func() string {
				n := 0
				for _, p := range items() {
					if p.Severity == sev {
						n++
					}
				}
				return strconv.Itoa(n)
			}).Style(bold, fixed, font(0.75))
		})
	}
	root := kit.Card().Style(fill, s.PaddingBottom(kit.Space(1))).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		ui.Row().BaseStyle(problemsHead).Style(fill, under).Children(func() {
			ui.Text(label).Style(bold, grows, single, font(0.8))
			tally("circle-x", s.Palette.Danger, ProbError)
			tally("triangle-alert", s.Palette.Warning, ProbWarning)
		})
		ui.Column().BaseStyle(listBase).Style(fill).FocusGroup(ui.Vertical).Children(func() {
			arrive := kit.Stagger()
			ui.For(files, func(f string) string { return f }, func(file string) {
				ui.Column().BaseStyle(down).Style(fill).Children(func() {
					ui.Row().BaseStyle(groupHead).Style(fill).Children(func() {
						ui.Icon(svg(glyphFor(file))).Style(square(14), muted)
						ui.Text(file).Style(mono, bold, fixed, font(0.8))
						kit.Numeric(func() string { return strconv.Itoa(len(of(file))) }).BaseStyle(groupCount).
							Style(bold, muted, pill, s.Background(s.Palette.Surface), font(0.7))
					})
					ui.For(func() []Problem { return of(file) }, problemID, func(p Problem) {
						b, _ := option(p.Message, selected, p.ID, problemPad, s.Palette.Accent.Alpha(0.12), func() {
							choose(root, "Problems", "selected", selected, p.ID, sound.Select, items, problemID)
						})
						arrive(b).Children(func() { problemFace(p, o.Line) })
					})
				})
			})
		})
	})
}

// problemFace shows a problem's level, message and line.
func problemFace(p Problem, line string) {
	glyph, ink := "triangle-alert", s.Palette.Warning
	if p.Severity == ProbError {
		glyph, ink = "circle-x", s.Palette.Danger
	}
	ui.Row().BaseStyle(rowFace).Style(fill).Children(func() {
		ui.Icon(svg(glyph)).Style(square(14), s.TextColor(ink))
		ui.Text(p.Message).Style(grows, single, font(0.85))
		kit.Numeric(fmt.Sprintf(line, p.Line)).Style(mono, muted, fixed, font(0.75))
	})
}
