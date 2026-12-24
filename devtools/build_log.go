package devtools

import (
	"fmt"
	"maps"
	"math"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BuildStep is one build stage with its output.
type BuildStep struct {
	Name     string
	State    StepState
	Duration time.Duration
	Lines    []string
}

// BuildLogOptions word the panel.
type BuildLogOptions struct{ Title, Running, Passed, Failed string }

// build is the steps with their total time.
type build struct {
	steps        []BuildStep
	total        time.Duration
	failed, busy bool
}

// BuildLog shows timed build steps; folds report changes; cue Toggle.
func BuildLog[V ui.ListValue[BuildStep]](steps V, o BuildLogOptions) ui.Element {
	def(&o.Title, "Build")
	read, name := listed[BuildStep](steps), func(b BuildStep) string { return b.Name }
	now := checked(func() build {
		v := build{steps: read()}
		if len(v.steps) == 0 {
			panic(fmt.Sprintf("devtools: BuildLog %q needs steps", o.Title))
		}
		for _, b := range v.steps {
			if b.State < StepPending || b.State > StepFailed || b.Duration < 0 {
				panic(fmt.Sprintf("devtools: BuildLog %q needs a state and a non-negative time", b.Name))
			}
			if b.Duration > math.MaxInt64-v.total {
				panic(fmt.Sprintf("devtools: BuildLog %q total time overflows", o.Title))
			}
			v.total += b.Duration
			v.failed = v.failed || b.State == StepFailed
			v.busy = v.busy || b.State == StepRunning || b.State == StepPending
		}
		unique("BuildLog", column(v.steps, name))
		return v
	})
	def(&o.Running, "Running")
	def(&o.Passed, "Passed")
	def(&o.Failed, "Failed")
	all := func() []BuildStep { return now.Get().steps }
	folds := ui.NewSignalFunc(map[string]bool{}, nil)
	root := card(ui.RoleList)
	return root.Children(func() {
		kit.CardHead("hammer", o.Title, func() {
			kit.Muted(func() string { return took(now.Get().total) }).Style(mono, rem(0.7), kept)
			kit.Chip(func() string {
				switch v := now.Get(); {
				case v.failed:
					return o.Failed
				case v.busy:
					return o.Running
				}
				return o.Passed
			}, func() s.Color {
				switch v := now.Get(); {
				case v.failed:
					return s.Palette.Danger
				case v.busy:
					return s.Palette.Accent
				}
				return s.Palette.Success
			})
		})
		ui.Column().BaseStyle(s.Padding(6)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(all, name, func(k string, step func() BuildStep) {
				shown := func() bool {
					open, set := folds.Get()[k]
					if !set {
						open = step().State == StepFailed
					}
					return open && len(step().Lines) > 0
				}
				at := place(all, name, k)
				arrive(ui.Column().Style(filled)).Children(func() {
					buildStep(step, shown, func() {
						open := !ui.Untrack(shown)
						next := maps.Clone(folds.Peek())
						next[k] = open
						folds.Set(next)
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("BuildLog", "toggled", "index", ui.Untrack(at), "open", open)
					})
				})
			})
		})
	})
}

// buildStep is a step; one with output folds.
func buildStep(step func() BuildStep, shown func() bool, toggle func()) {
	lines := func() []string { return step().Lines }
	some := func() bool { return len(lines()) > 0 }
	base := s.Of(across, s.Gap(8), s.Padding(8))
	head := func() {
		chevron(shown, some)
		stepMark(func() StepState { return step().State })
		ui.Text(func() string { return step().Name }).Style(rem(0.8), bold, restLine,
			s.When(func() bool { return step().State == StepFailed }, s.TextColor(s.Palette.Danger)))
		ui.Show(func() bool { return step().State != StepPending }, func() {
			kit.Numeric(func() string { return took(step().Duration) }).Style(mono, rem(0.7), muted, kept)
		})
	}
	ui.Show(some, func() {
		kit.Press(ui.ButtonBase().BaseStyle(base).Style(rowLook, s.Radius(kit.Radius(1)))).
			Label(func() string { return step().Name }).Expanded(shown).OnClick(toggle).Children(head)
	}, func() {
		ui.Box().BaseStyle(base).Style(filled).Children(head)
	})
	layout.Collapse(shown, func() { buildLines(lines) })
}

// buildLines is numbered build output.
func buildLines(lines func() []string) {
	// Padding indents; a margin beside a full width overflows.
	ui.Column().BaseStyle(s.Padding(0, 0, 6, 28)).Style(filled).Children(func() {
		box := ui.Column().BaseStyle(s.Padding(8, 10)).Style(filled, s.Radius(kit.Radius(1)), s.Background(s.Palette.SurfaceHover.Alpha(0.7)))
		box.Children(func() {
			places(func() int { return len(lines()) }, func(i int) {
				ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(10)).Style(filled).Children(func() {
					kit.Muted(strconv.Itoa(i+1)).BaseStyle(s.Width(24)).Style(mono, rem(0.68), kept, s.TextAlign(s.End))
					ui.Text(func() string { return nth(lines(), i) }).Style(mono, rem(0.7), flexible)
				})
			})
		})
	})
}
