package devtools

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeployStep is one pipeline step.
type DeployStep struct {
	Name     string
	State    StepState
	Duration time.Duration
}

// DeployInfo is one deploy of a commit to a stage.
type DeployInfo struct {
	Commit, Message, Author, Branch string
	Stage                           Stage
	Steps                           []DeployStep
}

// count is the steps in state.
func (d DeployInfo) count(state StepState) (n int) {
	for _, v := range d.Steps {
		if v.State == state {
			n++
		}
	}
	return n
}

// state sums up the steps; StepPending is queued.
func (d DeployInfo) state() StepState {
	done := d.count(StepDone)
	switch {
	case d.count(StepFailed) > 0:
		return StepFailed
	case done == len(d.Steps):
		return StepDone
	case d.count(StepRunning) > 0 || done > 0:
		return StepRunning
	}
	return StepPending
}

// DeployOptions word the card; Stages names the four stages.
type DeployOptions struct {
	Running, Ready, Failed, Queued string
	Stages                         [4]string
}

// Deploy is a deploy card with its steps.
func Deploy(info func() DeployInfo, o DeployOptions) ui.Element {
	read, name := orZero(info), func(v DeployStep) string { return v.Name }
	now := checked(func() DeployInfo {
		d := read()
		if d.Commit == "" || d.Message == "" || d.Author == "" || d.Branch == "" || len(d.Steps) == 0 {
			panic(fmt.Sprintf("devtools: Deploy %q needs a commit, message, author, branch and steps", d.Commit))
		}
		validStage("Deploy", d.Stage)
		for _, v := range d.Steps {
			if v.State < StepPending || v.State > StepFailed || v.Duration < 0 {
				panic(fmt.Sprintf("devtools: Deploy step %q needs a state and non-negative duration", v.Name))
			}
		}
		unique("Deploy", column(d.Steps, name))
		return d
	})
	def(&o.Running, "Building")
	def(&o.Ready, "Ready")
	def(&o.Failed, "Failed")
	def(&o.Queued, "Queued")
	return card(ui.RoleGroup).Children(func() {
		deployHead(now.Get, o)
		ui.Column().BaseStyle(s.Padding(8, 12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(func() []DeployStep { return now.Get().Steps }, name, func(k string, step func() DeployStep) {
				arrive(ui.Box().BaseStyle(across, s.Gap(10), s.Padding(6, 4)).Style(filled)).Children(func() {
					stepMark(func() StepState { return step().State })
					ui.Text(k).Style(rem(0.82), restLine, s.When(func() bool { return step().State == StepPending }, muted))
					ui.Show(func() bool { return step().Duration > 0 }, func() {
						kit.Muted(func() string { return took(step().Duration) }).Style(mono, rem(0.7), kept)
					})
				})
			})
		})
	})
}

// deployHead is the commit, its status and its progress.
func deployHead(now func() DeployInfo, o DeployOptions) {
	names := [...]string{StepPending: o.Queued, StepRunning: o.Running, StepDone: o.Ready, StepFailed: o.Failed}
	inks := [...]s.Color{StepPending: s.Palette.TextMuted, StepRunning: s.Palette.Accent, StepDone: s.Palette.Success, StepFailed: s.Palette.Danger}
	ink := func() s.Color { return inks[now().state()] }
	ui.Column().BaseStyle(s.Gap(8), s.Padding(16)).Style(underRule).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			tile("rocket", ink, 9)
			ui.Text(func() string { return now().Message }).Style(rem(0.9), bold, flexible)
			ui.DynamicOn(func() StepState { return now().state() }, func(v StepState) {
				kit.Arrive(kit.Chip(names[v], inks[v]), kit.From{Scale: 0.7, Fade: 1}, 0)
			})
		})
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled, s.Wrap(true)).Children(func() {
			EnvBadge(func() Stage { return now().Stage }, EnvBadgeOptions{Stages: o.Stages})
			ui.Box().BaseStyle(s.Padding(2, 6)).Style(s.Radius(kit.Radius(0.6)), s.Background(s.Palette.Surface)).Children(func() {
				ui.Text(func() string { return now().Commit }).Style(mono, rem(0.72), bold, kept)
			})
			ui.Box().BaseStyle(across, s.Gap(4)).Style(muted).Children(func() {
				glyph("git-branch", 14)
				ui.Text(func() string { return now().Branch }).Style(mono, rem(0.72), kept)
			})
			ui.Box().BaseStyle(metaBase).Children(func() {
				display.Avatar(func() string { return now().Author }, nil).Style(s.Size(kit.Space(6)), rem(0.55), kept)
				kit.Muted(func() string { return now().Author }).Style(rem(0.75), kept)
			})
		})
		meter(func() string { return now().Message }, func() float64 {
			return part(float64(now().count(StepDone)), float64(len(now().Steps)))
		}, ink, 1.5)
	})
}
