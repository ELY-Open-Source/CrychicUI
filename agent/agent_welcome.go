package agent

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Capability is one thing an agent can do.
type Capability struct {
	ID, Icon, Title, Text string
}

// AgentWelcomeOptions word the subtitle.
type AgentWelcomeOptions struct {
	Subtitle string
}

var (
	welcomeBase    = s.Of(s.Align(s.Center), s.Gap(20), s.Padding(24, 16))
	capabilityBase = s.Of(s.Gap(4), s.Padding(12))
	starterRow     = s.Of(across, s.Justify(s.Center), s.Wrap(true), s.Gap(8))
)

func capabilityID(k Capability) string { return k.ID }

// AgentWelcome greets with starter prompts and capabilities; rises in.
func AgentWelcome[V ui.ListValue[Suggestion]](greeting string, prompts V, capabilities []Capability, picked *ui.Signal[string], o AgentWelcomeOptions) ui.Element {
	missing := fmt.Sprintf("agent: AgentWelcome %q needs a greeting, prompts and a choice or -1", greeting)
	read := kit.List[Suggestion](prompts)
	if greeting == "" || read == nil || picked == nil {
		panic(missing)
	}
	name := fmt.Sprintf("agent: AgentWelcome %q", greeting)
	starters := listed(read, suggestionID, name, func(all []Suggestion) {
		if len(all) == 0 || !offers(all, suggestionID, picked.Get()) {
			panic(missing)
		}
		checkSuggestions(name, all)
	})
	titles := map[string]bool{}
	for _, k := range capabilities {
		if k.Icon == "" || k.Title == "" || titles[k.Title] {
			panic(fmt.Sprintf("agent: AgentWelcome %q capabilities need unique titles and icons", greeting))
		}
		titles[k.Title] = true
	}
	kit.Unique(capabilities, capabilityID, name)
	root := ui.Column().BaseStyle(welcomeBase).Style(filled).Role(ui.RoleGroup).Label(greeting)
	return kit.Arrive(root, kit.From{Y: 16, Fade: 1}, 0).Children(func() {
		welcomeHead(greeting, o.Subtitle)
		if len(capabilities) > 0 {
			capabilityGrid(capabilities)
		}
		ui.Row().BaseStyle(starterRow).Style(filled).FocusGroup(ui.Horizontal).Children(func() {
			arrive := staggered(kit.From{Y: 8, Fade: 1}, 300*time.Millisecond, 50*time.Millisecond)
			starters.each(func(id string, item func() Suggestion) {
				b := starter(item, func() bool { return picked.Get() == id })
				arrive(b).OnClick(func() {
					if picked.Peek() == id {
						return
					}
					picked.Set(id)
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("AgentWelcome", "picked", "index", starters.index(id))
				})
			})
		})
	})
}

// welcomeHead is the orb, greeting and subtitle.
func welcomeHead(greeting, subtitle string) {
	ui.Column().BaseStyle(s.Align(s.Center), s.Gap(8)).Children(func() {
		orb := ui.Box().BaseStyle(centered, s.Size(56)).Style(pill, s.Background(s.Palette.Accent), onAccent)
		kit.Arrive(orb, kit.From{Scale: 0.6, Fade: 1}, 80*time.Millisecond).Children(func() {
			ui.Icon(icon.Must("sparkles")).Style(s.Size(kit.Space(7)))
		})
		ui.Text(greeting).Style(bold, rem(1.4), s.TextAlign(s.Center))
		if subtitle != "" {
			kit.Muted(subtitle).Style(s.TextAlign(s.Center))
		}
	})
}

// capabilityGrid gives each capability a column.
func capabilityGrid(capabilities []Capability) {
	ui.Box().BaseStyle(s.Columns(s.Repeat(len(capabilities), s.Fr(1))), s.Gap(8)).Style(filled).Children(func() {
		arrive := staggered(kit.From{Y: 8, Fade: 1}, 150*time.Millisecond, 60*time.Millisecond)
		for _, k := range capabilities {
			card := ui.Column().BaseStyle(capabilityBase).Style(s.MinWidth(0), rounded(), s.Background(s.Palette.Surface))
			arrive(card).Children(func() {
				tile(k.Icon, always(s.Palette.Accent), 7)
				ui.Text(k.Title).Style(bold, rem(0.9))
				if k.Text != "" {
					note(k.Text, 0.8)
				}
			})
		}
	})
}
