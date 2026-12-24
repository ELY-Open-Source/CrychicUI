package navigation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CommanderOptions tune a Commander.
type CommanderOptions struct {
	// Empty shows when no command matches.
	Empty string
}

var (
	commandBase = s.Of(upward, s.Width(320), s.Gap(4), s.Padding(8))
	commandLook = s.Of(framed, s.Background(s.Palette.Background), s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: kit.Shade(0.12)}))
	commandFace = s.Of(across, s.Padding(6, 10))
	commandNone = s.Padding(8)
)

// Commander is a searchable command list; the highlight slides.
func Commander(label string, commands []string, onChoose func(command string), o CommanderOptions) ui.Element {
	if label == "" || len(commands) == 0 || onChoose == nil {
		panic(fmt.Sprintf("navigation: Commander %q needs commands and a choice or -1", label))
	}
	kit.Unique(commands, same, who("Commander", label))
	def(&o.Empty, "No matches")
	query, hi := ui.NewSignal(""), ui.NewSignal(0)
	matches := ui.NewMemoFunc(func() []string {
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		var out []string
		for _, cmd := range commands {
			if len(out) < 8 && strings.Contains(strings.ToLower(cmd), q) {
				out = append(out, cmd)
			}
		}
		return out
	}, slices.Equal)
	run := func(cmd string) {
		sound.Play(sound.Select)
		onChoose(cmd)
		kit.Log("Commander", "chose", "index", slices.Index(commands, cmd))
	}
	slide, r := slides(), kit.Radius(1)
	return ui.Column().BaseStyle(commandBase).Style(commandLook, s.Radius(r)).Children(func() {
		field := ui.SearchField(query).OnSubmit(func() {
			if now := matches.Peek(); len(now) > 0 {
				run(now[hi.Peek()])
			}
		})
		field.OnChange(func() { hi.Set(0) }).Label(label).Style(fill).OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || k.Key != ui.KeyDown && k.Key != ui.KeyUp {
				return false
			}
			by := 1
			if k.Key == ui.KeyUp {
				by = -1
			}
			hi.Set(max(0, min(hi.Peek()+by, len(matches.Peek())-1)))
			return true
		})
		ui.Show(func() bool { return len(matches.Get()) == 0 }, func() {
			kit.Muted(o.Empty).BaseStyle(commandNone).Style(kit.Enter)
		})
		ui.For(matches, same, func(cmd string) {
			b := ui.ButtonBase().Label(cmd).BaseStyle(line).Style(fill, s.Radius(r))
			// Only a pointer arriving takes the highlight.
			b.OnHover(func(in bool) {
				if i := slices.Index(matches.Peek(), cmd); in && i >= 0 {
					hi.Set(i)
				}
			}).OnClick(func() { run(cmd) }).Children(func() {
				on := func() bool { return slices.Index(matches.Get(), cmd) == hi.Get() }
				ui.Show(on, func() { ui.Box().Style(cover, tint, slide, s.Radius(r)) })
				ui.Row().BaseStyle(commandFace).Style(fill).Children(func() { ui.Text(cmd).Style(single) })
			})
		})
	})
}
