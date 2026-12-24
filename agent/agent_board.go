package agent

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BoardAgent is one card of an AgentBoard.
type BoardAgent struct {
	ID, Name, Task string
	Status         RunState
}

// AgentBoardOptions tune an AgentBoard.
type AgentBoardOptions struct {
	Status AgentStatusOptions
	Empty  string
}

var (
	boardBase  = s.Of(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(8))
	columnBase = s.Of(s.Gap(8), s.Padding(8))
	columnLook = s.Of(s.MinWidth(0), s.Background(s.Palette.Surface))
	cardBase   = s.Of(s.Gap(6), s.Padding(8))
)

// boardCard flies a card between one board's status columns.
type boardCard struct {
	board *byte
	id    string
}

// AgentBoard shows agents as cards in status columns; cards move.
func AgentBoard[V ui.ListValue[BoardAgent]](label string, agents V, o AgentBoardOptions) ui.Element {
	missing := fmt.Sprintf("agent: AgentBoard %q needs a label and agents", label)
	read := kit.List[BoardAgent](agents)
	if label == "" || read == nil {
		panic(missing)
	}
	id := func(a BoardAgent) string { return a.ID }
	cards := listed(read, id, fmt.Sprintf("agent: AgentBoard %q", label), func(all []BoardAgent) {
		if len(all) == 0 {
			panic(missing)
		}
		seen := map[string]bool{}
		for _, a := range all {
			if a.Name == "" || a.Status >= runStateCount || seen[a.Name] {
				panic(fmt.Sprintf("agent: AgentBoard %q needs unique named agents in known states", label))
			}
			seen[a.Name] = true
		}
	})
	def(&o.Empty, "None")
	names := o.Status.names()
	c, board := ui.Current(), new(byte)
	// Cards arrive once in their first column; moves fly.
	born, first := c.Now(), map[string]bool{}
	for _, a := range cards.all.Peek() {
		first[a.ID] = true
	}
	root := ui.Box().BaseStyle(boardBase).Style(filled).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		for _, state := range []RunState{Working, Blocked, Idle, Done} {
			some := cards.where(func(a BoardAgent) bool { return a.Status == state })
			column := ui.Column().BaseStyle(columnBase).Style(columnLook, rounded()).Role(ui.RoleList).Label(names[state])
			column.Children(func() {
				ui.Row().BaseStyle(across, s.Gap(6)).Style(filled).Children(func() {
					AgentStatus(always(state), o.Status)
					ui.Box().Style(s.Grow(1))
					kit.Numeric(func() string { return strconv.Itoa(len(some.all.Get())) }).Style(rem(0.8), muted)
				})
				ui.Show(some.empty, func() { kit.Muted(o.Empty).BaseStyle(s.Padding(8)).Style(muted, rem(0.8)) })
				arrive := staggered(kit.From{Y: 8, Scale: 0.96, Fade: 1}, 0, 50*time.Millisecond)
				some.each(func(id string, agent func() BoardAgent) {
					card := kit.Lift(agentCard(agent)).Style(ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Shadow: true,
						Pose: true, Position: true, Match: boardCard{board, id}}))
					if first[id] && c.Now().Sub(born) < time.Second {
						arrive(card)
					}
					delete(first, id)
				})
			})
		}
	})
}

// agentCard is an agent's avatar, name and task.
func agentCard(agent func() BoardAgent) ui.Element {
	name := func() string { return agent().Name }
	card := kit.Card().BaseStyle(cardBase).Style(filled).Role(ui.RoleListItem).Label(name)
	return card.Children(func() {
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			AgentAvatar(name, nil, func() bool { return agent().Status == Working })
			ui.Text(name).Style(bold, restLine)
		})
		ui.Show(func() bool { return agent().Task != "" }, func() { note(func() string { return agent().Task }, 0.8) })
	})
}
