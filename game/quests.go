package game

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuestStep is one objective of a quest.
type QuestStep struct {
	ID, Text string
	Done     bool
}

// Quest is one quest; Text and Reward are optional.
type Quest struct {
	ID, Title, Text, Reward string
	Steps                   []QuestStep
}

// done counts the finished steps.
func (q Quest) done() (n int) {
	for _, k := range q.Steps {
		if k.Done {
			n++
		}
	}
	return n
}

// QuestsOptions word the log; Track and Untrack take a title.
type QuestsOptions struct{ Title, Track, Untrack, Done, Steps string }

func stepID(k QuestStep) string { return k.ID }

// Quests is a quest log; tracking plays Select.
func Quests[L ui.ListValue[Quest]](quests L, tracked *ui.Signal[string], o QuestsOptions) ui.Element {
	def(&o.Title, "Quests")
	bad := fmt.Sprintf("game: Quests %q needs quests and a tracked title", o.Title)
	read, id := kit.List[Quest](quests), func(q Quest) string { return q.ID }
	if tracked == nil || read == nil {
		panic(bad)
	}
	now := checked(read, id, fmt.Sprintf("game: Quests %q", o.Title), func(all []Quest) {
		if len(all) == 0 {
			panic(bad)
		}
		for _, q := range all {
			if len(q.Steps) == 0 {
				panic(fmt.Sprintf("game: Quests %q needs steps", q.Title))
			}
			kit.Unique(q.Steps, stepID, fmt.Sprintf("game: Quests %q", q.Title))
		}
		unique("Quests", names(all, func(q Quest) string { return q.Title }))
	})
	def(&o.Track, "Track %s")
	def(&o.Untrack, "Stop tracking %s")
	def(&o.Done, "Complete")
	def(&o.Steps, "%d of %d")
	root := card().Role(ui.RoleList).Label(o.Title)
	return root.Children(func() {
		kit.CardHead("scroll", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(len(now.Get())) }, s.Palette.Accent)
		})
		ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, id, func(id string, at func() int, quest func() Quest) {
				on := func() bool { return tracked.Get() == id }
				arrive(questBox(quest, on, o, func() {
					to := id
					if tracked.Peek() == id {
						to = ""
					}
					tracked.Set(to)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Quests", "tracked", "index", ui.Untrack(at), "on", to != "")
				}))
			})
		})
	})
}

// questBox is a quest with its steps; track pins it.
func questBox(quest func() Quest, on func() bool, o QuestsOptions, track func()) ui.Element {
	title := func() string { return quest().Title }
	complete := func() bool { return quest().done() == len(quest().Steps) }
	ink := either(complete, s.Palette.Success, s.Palette.Accent)
	box := ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(filled, eased, s.Radius(kit.Radius(1)), s.BorderWidth(1),
		s.BorderColor(either(on, s.Palette.Accent, s.Palette.Border)),
		s.Background(either(on, s.Palette.Accent.Alpha(0.05), s.Palette.Background)))
	return box.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(10)).Style(filled).Children(func() {
			tile("scroll", ink, 8)
			ui.Text(title).Style(rem(0.85), bold, restLine)
			kit.Chip(func() string {
				if complete() {
					return o.Done
				}
				return fmt.Sprintf(o.Steps, quest().done(), len(quest().Steps))
			}, ink)
			lit := s.Palette.Accent.Alpha(0.15)
			b := kit.Press(ui.ButtonBase().BaseStyle(centered, s.Size(32)).Style(kept, pill,
				fill(either(on, lit, s.Palette.Background), either(on, lit, s.Palette.SurfaceHover)))).
				Checked(on).Label(func() string {
				if on() {
					return fmt.Sprintf(o.Untrack, title())
				}
				return fmt.Sprintf(o.Track, title())
			})
			b.OnClick(track).Children(func() {
				glyph("map-pin", 16).Style(eased, s.TextColor(either(on, s.Palette.Accent, s.Palette.TextMuted)))
			})
		})
		ui.Show(func() bool { return quest().Text != "" }, func() {
			kit.Muted(func() string { return quest().Text }).Style(rem(0.75), filled)
		})
		ui.Column().BaseStyle(s.Gap(4)).Style(filled).Children(func() {
			rows(func() []QuestStep { return quest().Steps }, stepID, func(_ string, _ func() int, step func() QuestStep) { questLine(step) })
		})
		meter(title, func() float64 { return float64(quest().done()) / float64(max(1, len(quest().Steps))) }, ui.AnimateColorTo(ink, ui.Snappy), 1.25)
		ui.Show(func() bool { return quest().Reward != "" }, func() {
			ui.Box().BaseStyle(across, s.Gap(6)).Style(inked(s.Palette.Warning)).Children(func() {
				glyph("gift", 14)
				ui.Text(func() string { return quest().Reward }).Style(rem(0.72), bold, s.MinWidth(0))
			})
		})
	})
}

// questLine is a step with its check.
func questLine(step func() QuestStep) {
	done := func() bool { return step().Done }
	ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
		ui.Show(done, func() {
			kit.Arrive(glyph("circle-check", 14).Style(inked(s.Palette.Success)), kit.From{Scale: 0.5, Fade: 1}, 0)
		}, func() { glyph("circle", 14).Style(inked(s.Palette.TextMuted)) })
		ui.Text(func() string { return step().Text }).Style(rem(0.75), flexible, s.When(done, inked(s.Palette.TextMuted)))
	})
}
