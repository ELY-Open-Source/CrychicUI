package agent

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Memory is one remembered fact.
type Memory struct {
	ID, Fact, Saved string
}

// MemoriesOptions tune a Memories list.
type MemoriesOptions struct {
	Count, Empty, Remove string
}

var (
	memoryBase = s.Of(across, s.Gap(8), s.Padding(6, 8))
	memoryLook = s.Of(filled, hovering, s.Exit(s.Collapse(true)), ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Height: true}))
	forgetBase = s.Of(across, s.Justify(s.Center), s.Size(28))
	forgetLook = s.Of(kept, pill, muted, s.Opacity(0.45), s.GroupHover(s.Opacity(1)), s.Focused(s.Opacity(1)),
		s.Hover(s.Background(s.Palette.Danger.Alpha(0.12)), s.TextColor(s.Palette.Danger)))
)

// Memories lists remembered facts with delete.
func Memories(label string, facts *ui.Signal[[]Memory], o MemoriesOptions) ui.Element {
	if label == "" || facts == nil {
		panic(fmt.Sprintf("agent: Memories %q needs a label and facts", label))
	}
	kept := listed(facts.Get, func(m Memory) string { return m.ID }, fmt.Sprintf("agent: Memories %q", label), func(all []Memory) {
		seen := map[string]bool{}
		for _, m := range all {
			if m.Fact == "" || seen[m.Fact] {
				panic(fmt.Sprintf("agent: Memories %q facts must be unique and not empty", label))
			}
			seen[m.Fact] = true
		}
	})
	def(&o.Count, "%d remembered")
	def(&o.Empty, "Nothing remembered yet")
	def(&o.Remove, "Forget")
	root := ui.Column().BaseStyle(s.Gap(4), s.Padding(12)).Style(panel, rounded()).Role(ui.RoleList).Label(label)
	forget := func(id string) {
		facts.Set(slices.DeleteFunc(slices.Clone(facts.Peek()), func(m Memory) bool { return m.ID == id }))
		root.SetChanged()
		sound.Play(sound.Delete)
		kit.Log("Memories", "forgot", "left", len(facts.Peek()))
	}
	return root.Children(func() {
		ui.Row().BaseStyle(across, s.Gap(8), s.Padding(0, 0, 4, 0)).Style(filled).Children(func() {
			tile("brain", always(s.Palette.Accent), 7)
			ui.Text(label).Style(bold, restLine)
			ui.Text(func() string { return fmt.Sprintf(o.Count, len(kept.all.Get())) }).Style(rem(0.8), muted).
				ContentTransition(ui.ContentTransition{})
		})
		ui.Show(kept.empty, func() {
			empty := ui.Column().BaseStyle(s.Align(s.Center), s.Gap(4), s.Padding(20)).Style(filled)
			kit.Arrive(empty, kit.From{Fade: 1}, 0).Children(func() {
				glyph("brain").Style(muted)
				kit.Muted(o.Empty)
			})
		})
		arrive := staggered(kit.From{Y: 4, Fade: 1}, 0, 30*time.Millisecond)
		kept.each(func(id string, memory func() Memory) {
			arrive(memoryRow(memory, o.Remove, func() { forget(id) }))
		})
	})
}

// memoryRow is a fact, when it was saved and forget.
func memoryRow(memory func() Memory, word string, forget func()) ui.Element {
	return ui.Row().BaseStyle(memoryBase).Style(memoryLook, rounded()).Group().Children(func() {
		ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
			ui.Text(func() string { return memory().Fact })
			ui.Show(func() bool { return memory().Saved != "" }, func() { note(func() string { return memory().Saved }, 0.75) })
		})
		b := kit.Press(ui.ButtonBase().BaseStyle(forgetBase).Style(forgetLook).Tooltip(word).
			Label(func() string { return word + " " + memory().Fact }))
		b.OnClick(forget).Children(func() { glyph("trash-2") })
	})
}
