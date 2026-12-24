package content

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Prop is one documented property.
type Prop struct {
	ID, Name, Type, Default, Text string
	Required                      bool
}

// PropTableOptions word the table; Default formats a default.
type PropTableOptions struct{ Title, Required, Default string }

// PropTable lists props with types and defaults.
func PropTable(props []Prop, o PropTableOptions) ui.Element {
	def(&o.Title, "Props")
	def(&o.Required, "Required")
	def(&o.Default, "Default: %s")
	for _, p := range props {
		if blank(p.Type) {
			panic(fmt.Sprintf("content: PropTable prop %q needs a type", p.Name))
		}
	}
	distinct("PropTable", props, func(p Prop) string { return p.Name }, func(p Prop) string { return p.ID })
	return card().Role(ui.RoleTable).Label(o.Title).Children(func() {
		head("braces", o.Title, func() { kit.Chip(strconv.Itoa(len(props)), s.Palette.TextMuted) }, s.Gap(8), s.Padding(16, 16, 8, 16))
		ui.Column().Style(filled).Children(func() {
			arrive := kit.Stagger()
			for _, p := range props {
				arrive(ui.Column().BaseStyle(s.Gap(6), s.Padding(12, 16)).Style(filled, above).Role(ui.RoleRow)).Children(func() { propRow(p, o) })
			}
		})
	})
}

// propRow is a prop's name and type over its text.
func propRow(p Prop, o PropTableOptions) {
	ui.Box().BaseStyle(across, wraps, s.Gap(8)).Style(filled).Children(func() {
		say(p.Name, 0.84, mono, bold, kept, line).BaseStyle(s.MaxWidth(240)).Role(ui.RoleRowHeader)
		say(p.Type, 0.72, mono, accented, kept, line, rounded(1), s.Background(s.Palette.Accent.Alpha(0.1))).
			BaseStyle(s.Padding(1, 6), s.MaxWidth(240)).Role(ui.RoleCell)
		if p.Required {
			say(o.Required, 0.66, bold, kept, line, s.TextColor(s.Palette.Danger)).BaseStyle(s.MaxWidth(120)).Role(ui.RoleCell)
		}
	})
	if p.Text != "" {
		mute(p.Text, 0.8, filled).Role(ui.RoleCell)
	}
	if p.Default != "" {
		mute(fmt.Sprintf(o.Default, p.Default), 0.72, mono, fullLine).Role(ui.RoleCell)
	}
}
