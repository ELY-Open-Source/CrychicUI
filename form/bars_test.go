package form

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestActionBar(t *testing.T) {
	dirty := ui.NewSignal(false)
	saved, cancelled := 0, 0
	tt := open(t, 400, 300, func() {
		ui.Column().Style(s.Size(400, 300)).Children(func() {
			ActionBar(dirty, counts(&saved), counts(&cancelled), ActionBarOptions{}, func() { ui.Text("content") })
		})
	})
	uitest.Rests(t, tt, "ActionBar hidden")
	shown(t, tt, "content")
	if err := tt.Click("Save"); err == nil {
		t.Fatal("hidden bar's Save took a click")
	}
	if saved != 0 {
		t.Fatal("hidden bar saved")
	}
	dirty.Set(true)
	tt.Frame()
	uitest.Settles(t, tt, "ActionBar shown")
	before := uitest.Baseline()
	click(t, tt, "Save")
	click(t, tt, "Cancel")
	if saved != 1 || cancelled != 1 {
		t.Errorf("saved %d, cancelled %d", saved, cancelled)
	}
	cues(t, before, sound.Success, sound.Tap)
	rejects(t, "form: ActionBar needs content", func() { ActionBar(dirty, nop, nop, ActionBarOptions{}, nil) })
}

func TestDirtyBar(t *testing.T) {
	dirty := ui.NewSignal(true)
	discarded, saved := 0, 0
	before := uitest.Baseline()
	tt := open(t, 400, 120, func() { DirtyBar(dirty, counts(&discarded), counts(&saved), DirtyBarOptions{}) })
	uitest.Rests(t, tt, "DirtyBar")
	shown(t, tt, "Unsaved changes")
	click(t, tt, "Discard")
	click(t, tt, "Save")
	dirty.Set(false)
	tt.Frame()
	uitest.Settles(t, tt, "DirtyBar hidden")
	if err := tt.Click("Save"); err == nil {
		t.Fatal("hidden bar's Save took a click")
	}
	if discarded != 1 || saved != 1 {
		t.Errorf("discarded %d, saved %d", discarded, saved)
	}
	cues(t, before, sound.Close, sound.Success)
}

func TestErrorSummary(t *testing.T) {
	errs := list[feedback.FormError]()
	var name, email ui.Element
	before := uitest.Baseline()
	tt := open(t, 400, 400, func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			ErrorSummary(errs, ErrorSummaryOptions{})
			name = ui.TextInput(text("")).Label("Name")
			email = ui.TextInput(text("")).Label("Email")
		})
	})
	hidden(t, tt, "Fix 0 problems")
	cues(t, before)
	errs.Set([]feedback.FormError{{ID: "name", Message: "Name is required", Field: name}, {ID: "email", Message: "Email is invalid", Field: email}})
	tt.Frame()
	uitest.Settles(t, tt, "ErrorSummary")
	shown(t, tt, "Fix 2 problems")
	click(t, tt, "Email is invalid")
	if !tt.Focused("Email") {
		t.Error("click did not focus the field")
	}
	cues(t, before, sound.Error, sound.Tap)
	errs.Set(errs.Peek()[:1])
	tt.Frame()
	uitest.Rests(t, tt, "ErrorSummary with one")
	shown(t, tt, "Fix 1 problems")
	errs.Set(nil)
	tt.Frame()
	uitest.Settles(t, tt, "ErrorSummary leaving")
	hidden(t, tt, "Name is required")
	cues(t, before, sound.Error, sound.Tap)
}

func TestErrorSummaryCuesFirstErrors(t *testing.T) {
	before := uitest.Baseline()
	open(t, 400, 400, func() {
		in := ui.TextInput(text("")).Label("Name")
		ErrorSummary([]feedback.FormError{{ID: "name", Message: "Name is required", Field: in}}, ErrorSummaryOptions{})
	})
	cues(t, before, sound.Error)
}

func TestHelpPopover(t *testing.T) {
	const help = "The slug is the last part of the link."
	clicks := 0
	before := uitest.Baseline()
	tt := open(t, 400, 300, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			HelpPopover("About the slug", help, HelpPopoverOptions{OnClick: counts(&clicks)})
		})
	})
	click(t, tt, "About the slug")
	uitest.Rests(t, tt, "HelpPopover")
	shown(t, tt, help)
	tt.Key(0, ui.KeyEscape)
	uitest.Rests(t, tt, "HelpPopover closed")
	hidden(t, tt, help)
	click(t, tt, "About the slug")
	uitest.Rests(t, tt, "HelpPopover again")
	shown(t, tt, help)
	cues(t, before, sound.Open, sound.Open)
	if clicks != 2 {
		t.Errorf("OnClick ran %d times, want 2", clicks)
	}
	rejects(t, "form: HelpPopover needs a label and help", func() { HelpPopover("A", "", HelpPopoverOptions{}) })
}

func TestRequiredLegend(t *testing.T) {
	tt := open(t, 300, 60, func() { RequiredLegend(RequiredLegendOptions{Text: "Needed"}) })
	uitest.Settles(t, tt, "RequiredLegend")
	shown(t, tt, "Needed")
	shown(t, tt, "*")
}

func TestAutosaveForm(t *testing.T) {
	edits, note := ui.NewSignal(uint64(0)), text("")
	tt, saves := show(t, 400, 200, func() ui.Element {
		return AutosaveForm(edits, AutosaveFormOptions{}, func() {
			ui.TextInput(note).OnChange(func() { edits.Set(edits.Peek() + 1) }).Label("Note")
		})
	})
	if tt.HasText("Saved") || tt.HasText("Saving…") {
		t.Error("status shown before any edit")
	}
	typeInto(t, tt, "Note", "hi")
	shown(t, tt, "Saving…")
	tt.Advance(500 * time.Millisecond)
	typeInto(t, tt, "Note", "!")
	tt.Advance(700 * time.Millisecond)
	if *saves != 0 {
		t.Fatal("saved before the pause ended")
	}
	tt.Advance(time.Second)
	uitest.Rests(t, tt, "AutosaveForm")
	heard(t, saves, 1, "AutosaveForm")
	shown(t, tt, "Saved")
	rejects(t, "form: AutosaveForm needs edits, content and a delay of 0 or more, not -1ns", func() {
		AutosaveForm(edits, AutosaveFormOptions{Delay: -1}, nop)
	})
}

func TestAutosaveFormStopsWithItsView(t *testing.T) {
	edits, on, saves := ui.NewSignal(uint64(0)), ui.NewSignal(true), 0
	tt := open(t, 400, 200, func() {
		ui.Show(on, func() { AutosaveForm(edits, AutosaveFormOptions{}, nop).OnChange(counts(&saves)) })
	})
	edits.Set(1)
	tt.Frame()
	on.Set(false)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if saves != 0 {
		t.Errorf("saved %d times after it went", saves)
	}
}

func TestErrorSummaryTakesNoErrors(t *testing.T) {
	before := uitest.Baseline()
	tt := open(t, 400, 400, func() { ErrorSummary([]feedback.FormError(nil), ErrorSummaryOptions{}) })
	if texts := tt.Texts(); len(texts) != 0 {
		t.Errorf("texts %q, want none", texts)
	}
	cues(t, before)
}
