package agent

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ApprovalOptions name the title, buttons and outcomes.
type ApprovalOptions struct {
	Title, Allow, Deny, Allowed, Denied string
}

var (
	approvalBase = s.Of(s.Gap(12), s.Padding(16))
	approvalLook = s.Of(filled, s.BorderColor(s.Palette.Warning), snappy)
	commandLook  = s.Of(filled, mono, s.Background(s.Palette.Surface))
)

// Approval asks "allow this action?" with Allow and Deny.
func Approval(tool, action, reason string, decision *ui.Signal[Decision], o ApprovalOptions) ui.Element {
	bad := fmt.Sprintf("agent: Approval %q needs a tool, an action and a decision", tool)
	if tool == "" || action == "" || decision == nil {
		panic(bad)
	}
	known(decision, bad)
	def(&o.Title, "Allow this action?")
	def(&o.Allow, "Allow")
	def(&o.Deny, "Deny")
	def(&o.Allowed, "Allowed")
	def(&o.Denied, "Denied")
	root := kit.Card().BaseStyle(approvalBase).Style(approvalLook,
		s.When(func() bool { return decision.Get() != Undecided }, s.BorderColor(s.Palette.Border))).Role(ui.RoleGroup).Label(o.Title)
	decide := func(d Decision, cue sound.Cue, event string) func() {
		return func() {
			decision.Set(d)
			root.SetChanged()
			sound.Play(cue)
			kit.Log("Approval", event)
		}
	}
	return root.Children(func() {
		ui.Row().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
			tile("shield-alert", always(s.Palette.Warning), 9)
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				ui.Text(o.Title).Style(bold)
				note(tool, 0.8).Style(mono, oneLine)
			})
		})
		ui.Text(action).BaseStyle(s.Padding(8, 12)).Style(commandLook, rem(0.85), rounded())
		if reason != "" {
			note(reason, 0.85)
		}
		ui.Box().Style(filled).Children(func() {
			verdict(decision, o.Allowed, o.Denied, func() {
				ui.Row().BaseStyle(across, s.Justify(s.End), s.Gap(8)).Style(filled).Children(func() {
					textButton(o.Deny, 6, 16, quiet, s.Attr{}).OnClick(decide(Denied, sound.Close, "denied"))
					textButton(o.Allow, 6, 16, solid, bold).OnClick(decide(Allowed, sound.Success, "allowed"))
				})
			})
		})
	})
}
