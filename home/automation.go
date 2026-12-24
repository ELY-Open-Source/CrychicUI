package home

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Rule is a when-then automation; Last is shown as given.
type Rule struct {
	Name, When, Then, WhenIcon, ThenIcon, Last string
}

// AutomationOptions word the rule; Switch takes the name.
type AutomationOptions struct{ When, Then, Switch string }

var (
	stepBase = s.Of(row, s.Gap(10), s.Padding(10))
	discBase = s.Of(middle, s.Size(32, 32))
)

// Automation shows a when-then rule with a switch; cue Toggle.
func Automation(r Rule, on *ui.Signal[bool], o AutomationOptions) ui.Element {
	if strings.TrimSpace(r.Name) == "" || r.When == "" || r.Then == "" || r.WhenIcon == "" || r.ThenIcon == "" || on == nil {
		panic(fmt.Sprintf("home: Automation %q needs a when, a then, their icons and an on state", r.Name))
	}
	def(&o.When, "When")
	def(&o.Then, "Then")
	def(&o.Switch, "Switch %s")
	root := card(cardBase).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Row().BaseStyle(lineBase).Style(filled).Children(func() {
			tile(always("workflow"), always(s.Palette.Accent), 10, on.Get)
			heading(r.Name, 0.9, 1, func() { place(r.Last) })
			toggle(root, "Automation", fmt.Sprintf(o.Switch, r.Name), on)
		})
		live := ui.AnimateTo(func() float32 { return 0.45 + 0.55*unit(on.Get()) }, ui.Smooth)
		ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center)).Style(filled, ui.LiveOpacity(live)).Children(func() {
			step(o.When, r.When, r.WhenIcon, s.Palette.Warning)
			glyph("arrow-down", 14).Style(muted)
			step(o.Then, r.Then, r.ThenIcon, s.Palette.Accent)
		})
	})
}

// step is one half of a rule.
func step(head, text, mark string, ink s.Color) {
	ui.Row().BaseStyle(stepBase).Style(filled, s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Background(ink.Alpha(0.05))).Children(func() {
		ui.Box().BaseStyle(discBase).Style(kept, pill, s.Background(ink.Alpha(0.14)), s.TextColor(ink)).
			Children(func() { glyph(mark, 16) })
		ui.Column().BaseStyle(s.Gap(1)).Style(rest).Children(func() {
			line(head, 0.64).Style(muted, bold, filled)
			ui.Text(text).Style(s.FontSize(kit.Rem(0.82)), filled, s.MinWidth(0))
		})
	})
}
