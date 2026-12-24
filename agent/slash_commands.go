package agent

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Command is one entry of SlashCommands.
type Command struct {
	ID, Name, Description, Icon string
}

// SlashCommandsOptions word the empty list.
type SlashCommandsOptions struct {
	Empty string
}

var (
	commandsLook = s.Of(panel, s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: kit.Shade(0.12)}))
	commandBase  = s.Of(across, s.Gap(10), s.Padding(6, 8))
	commandOn    = s.Of(hovering, s.Checked(tinted))
)

// SlashCommands lists the commands matching a "/" prompt.
func SlashCommands[V ui.ListValue[Command], Q ui.StringValue](label string, commands V, query Q, picked *ui.Signal[string], o SlashCommandsOptions) ui.Element {
	missing := fmt.Sprintf("agent: SlashCommands %q needs a label, commands and a choice", label)
	read := kit.List[Command](commands)
	if label == "" || read == nil || picked == nil {
		panic(missing)
	}
	need(fmt.Sprintf("SlashCommands %q", label), "query", query)
	all := listed(read, func(c Command) string { return c.ID }, fmt.Sprintf("agent: SlashCommands %q", label), func(now []Command) {
		if len(now) == 0 {
			panic(missing)
		}
		seen := map[string]bool{}
		for _, c := range now {
			if len(c.Name) < 2 || c.Name[0] != '/' || c.Icon == "" || seen[c.Name] {
				panic(fmt.Sprintf("agent: SlashCommands %q commands need unique /names and icons", label))
			}
			seen[c.Name] = true
		}
	})
	def(&o.Empty, "No matching commands")
	typed := str(query)
	q := ui.NewMemo(func() string { return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(typed()), "/")) })
	hits := all.where(func(c Command) bool { return strings.HasPrefix(strings.ToLower(c.Name[1:]), q.Get()) })
	root := ui.Column().BaseStyle(s.Gap(2), s.Padding(4)).Style(commandsLook, rounded()).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
		arrive := staggered(kit.From{Y: 4, Fade: 1}, 0, 25*time.Millisecond)
		hits.each(func(id string, command func() Command) {
			arrive(commandRow(command, func() bool { return picked.Get() == id })).OnClick(func() {
				if picked.Peek() == id {
					return
				}
				picked.Set(id)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("SlashCommands", "selected")
			})
		})
		ui.Show(hits.empty, func() {
			ui.Row().BaseStyle(across, s.Gap(8), s.Padding(12)).Children(func() {
				glyph("search-x").Style(muted)
				kit.Muted(o.Empty)
			})
		})
	})
}

// commandRow is a command's icon, name and description.
func commandRow(command func() Command, on func() bool) ui.Element {
	name := func() string { return command().Name }
	b := kit.Press(ui.ButtonBase().BaseStyle(commandBase).Style(filled, commandOn, rounded()).Label(name).Checked(on))
	return b.Children(func() {
		tile(func() string { return command().Icon }, always(s.Palette.Accent), 7)
		ui.Column().Style(flexible).Children(func() {
			ui.Text(name).Style(mono, rem(0.85), bold, oneLine)
			ui.Show(func() bool { return command().Description != "" }, func() {
				note(func() string { return command().Description }, 0.8).Style(s.MinWidth(0), oneLine)
			})
		})
	})
}
