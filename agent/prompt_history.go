package agent

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PastPrompt is one entry of a PromptHistory, newest first.
type PastPrompt struct {
	ID, Text string
}

// PromptHistoryOptions name the list and buttons.
type PromptHistoryOptions struct {
	Label, Older, Newer, Format string
}

var (
	pastBase = s.Of(across, s.Gap(8), s.Padding(6, 8))
	pastLook = s.Of(filled, s.Background(s.Palette.Accent.Alpha(0)), snappy)
)

// PromptHistory recalls earlier prompts with Up and Down; cue Tick.
func PromptHistory[V ui.ListValue[PastPrompt]](entries V, at *ui.Signal[string], o PromptHistoryOptions) ui.Element {
	read, id := kit.List[PastPrompt](entries), func(e PastPrompt) string { return e.ID }
	missing := func(i, n int) string {
		return fmt.Sprintf("agent: PromptHistory needs entries and a position, got %d of %d", i, n)
	}
	if read == nil {
		panic(missing(-1, 0))
	}
	if at == nil {
		panic(missing(-1, len(ui.Untrack(read))))
	}
	def(&o.Label, "Recent prompts")
	past := listed(read, id, fmt.Sprintf("agent: PromptHistory %q", o.Label), func(all []PastPrompt) {
		if at.Get() == "" || !offers(all, id, at.Get()) {
			panic(missing(-1, len(all)))
		}
		for _, e := range all {
			if e.Text == "" {
				panic("agent: PromptHistory entries must not be empty")
			}
		}
	})
	def(&o.Older, "Older")
	def(&o.Newer, "Newer")
	def(&o.Format, "%d of %d")
	place, last := func() int { return past.index(at.Get()) }, func() int { return len(past.all.Get()) - 1 }
	root := ui.Column().BaseStyle(s.Gap(4), s.Padding(8)).Style(panel, ringed, rounded()).Focusable().Role(ui.RoleList).Label(o.Label)
	var older, newer ui.Element
	move := func(d int) func() {
		return func() {
			i := place() + d
			if i < 0 || i > last() {
				return
			}
			at.Set(past.all.Peek()[i].ID)
			// A button turning off hands its focus to the list.
			if i == last() && older.Focused() || i == 0 && newer.Focused() {
				root.Focus(ui.FocusOptions{NoRing: true})
			}
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("PromptHistory", "at", "index", i)
		}
	}
	root.OnShortcut(0, ui.KeyUp, move(1)).OnShortcut(0, ui.KeyDown, move(-1))
	return root.Children(func() {
		ui.Row().BaseStyle(across, s.Gap(4), s.Padding(0, 0, 0, 4)).Style(filled).Children(func() {
			glyph("history").Style(muted)
			ui.Text(o.Label).Style(bold, rem(0.85), restLine)
			kit.Numeric(func() string { return fmt.Sprintf(o.Format, place()+1, last()+1) }).Style(rem(0.75), muted)
			older = round(o.Older, "arrow-up").Disabled(func() bool { return place() == last() }).OnClick(move(1))
			newer = round(o.Newer, "arrow-down").Disabled(func() bool { return place() == 0 }).OnClick(move(-1))
		})
		arrive := staggered(kit.From{Y: 4, Fade: 1}, 0, 30*time.Millisecond)
		past.each(func(id string, entry func() PastPrompt) {
			arrive(pastRow(func() string { return entry().Text }, func() bool { return at.Get() == id }))
		})
	})
}

// pastRow is a prompt, marked while on.
func pastRow(text func() string, on func() bool) ui.Element {
	row := ui.Row().BaseStyle(pastBase).Style(pastLook, rounded(), s.When(on, tinted)).Role(ui.RoleListItem).Label(text)
	return row.Children(func() {
		ui.Box().BaseStyle(s.Size(2, 16)).Style(kept, pill, s.Background(s.Palette.Accent.Alpha(0)), snappy,
			s.When(on, s.Background(s.Palette.Accent)))
		ui.Text(text).Style(rem(0.85), restLine, s.When(func() bool { return !on() }, muted))
	})
}
