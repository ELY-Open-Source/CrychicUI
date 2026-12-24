package form

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Setting is a switch row (On) or select row (Choice).
type Setting struct {
	Title, Description string
	On                 *ui.Signal[bool]
	Choice             *ui.Signal[string]
	Choices            []string
}

// SettingGroup is a titled list of settings.
type SettingGroup struct {
	Title    string
	Settings []Setting
}

// SettingsForm lays out grouped switch and select rows.
func SettingsForm(groups []SettingGroup) ui.Element {
	if len(groups) == 0 {
		panic("form: SettingsForm needs groups")
	}
	for _, g := range groups {
		for _, p := range g.Settings {
			if p.Title == "" || (p.On == nil) == (p.Choice == nil) {
				panic(fmt.Sprintf("form: setting %q needs a title and exactly one of On or Choice", p.Title))
			}
		}
	}
	root := stack(s.Gap(24))
	return root.Children(func() {
		for _, g := range groups {
			layout.Section(g.Title, func() {
				for _, p := range g.Settings {
					setting(root, p)
				}
			})
		}
	})
}

// setting is one row of a SettingsForm.
func setting(root ui.Element, p Setting) {
	if p.On != nil {
		edited(root, choice.ToggleRow(p.Title, p.Description, p.On)).OnChange(func() {
			kit.Log("SettingsForm", "toggled", "setting", p.Title, "on", p.On.Peek())
		})
		return
	}
	ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
		ui.Column().BaseStyle(s.Gap(2)).Style(share).Children(func() {
			ui.Text(p.Title).Style(s.FontWeight(500))
			if p.Description != "" {
				kit.Muted(p.Description)
			}
		})
		edited(root, choice.Dropdown(p.Title, p.Choices, p.Choice)).
			OnChange(func() { kit.Log("SettingsForm", "selected", "setting", p.Title) })
	})
}
