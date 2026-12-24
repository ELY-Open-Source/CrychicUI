package form

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestFormCard(t *testing.T) {
	saved, cancelled := 0, 0
	before := uitest.Baseline()
	tt := open(t, 400, 300, func() {
		FormCard("Account", counts(&saved), counts(&cancelled), FormCardOptions{Description: "Your details"}, func() { ui.Text("body") })
	})
	uitest.Settles(t, tt, "FormCard")
	shown(t, tt, "Your details")
	shown(t, tt, "body")
	click(t, tt, "Save")
	click(t, tt, "Cancel")
	if saved != 1 || cancelled != 1 {
		t.Errorf("saved %d, cancelled %d", saved, cancelled)
	}
	cues(t, before, sound.Tap, sound.Tap)
	rejects(t, "form: FormCard needs a title and content", func() { FormCard("A", nop, nop, FormCardOptions{}, nil) })
}

func TestFormSection(t *testing.T) {
	tt := open(t, 400, 200, func() {
		FormSection("Billing", FormSectionOptions{Description: "Where we send invoices"}, func() { ui.Text("body") })
	})
	uitest.Settles(t, tt, "FormSection")
	if uitest.Find(t, tt, "Where we send invoices").Y >= uitest.Find(t, tt, "body").Y {
		t.Error("description not above the fields")
	}
	rejects(t, "form: FormSection needs a title and content", func() { FormSection("", FormSectionOptions{}, nop) })
}

func TestFormRowStacksWhenNarrow(t *testing.T) {
	view := func() { FormRow([]func(){func() { ui.Text("first") }, func() { ui.Text("last") }}) }
	wide := open(t, 800, 200, view)
	wide.Advance(time.Second)
	if a, b := uitest.Find(t, wide, "first"), uitest.Find(t, wide, "last"); a.Y != b.Y || a.X >= b.X {
		t.Errorf("wide: %v and %v not side by side", a, b)
	}
	narrow := open(t, 300, 200, view)
	narrow.Advance(time.Second)
	if a, b := uitest.Find(t, narrow, "first"), uitest.Find(t, narrow, "last"); a.Y >= b.Y {
		t.Errorf("narrow: %v and %v not stacked", a, b)
	}
	rejects(t, "form: FormRow needs fields", func() { FormRow(nil) })
}

// shakes checks that frames differ from the one at rest.
func shakes(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	var frames []uint64
	for range 15 {
		tt.Advance(20 * time.Millisecond)
		frames = append(frames, shot(tt))
	}
	uitest.Rests(t, tt, what)
	if rest := shot(tt); !slices.ContainsFunc(frames, func(h uint64) bool { return h != rest }) {
		t.Errorf("%s did not shake", what)
	}
}

func TestFieldGroup(t *testing.T) {
	name, problem := text(""), text("")
	tt := open(t, 400, 200, func() {
		FieldGroup("Name", FieldGroupOptions{Help: "As on your card", Error: problem.Get}, func() { ui.TextInput(name) })
	})
	shown(t, tt, "As on your card")
	typeInto(t, tt, "Name", "Ada")
	if name.Peek() != "Ada" {
		t.Fatalf("label click did not focus the input: %q", name.Peek())
	}
	tt.Key(0, ui.KeyTab)
	uitest.Rests(t, tt, "FieldGroup")
	problem.Set("Too short")
	tt.Frame()
	shown(t, tt, "Too short")
	shakes(t, tt, "FieldGroup error")
	problem.Set("")
	tt.Frame()
	hidden(t, tt, "Too short")
	rejects(t, "form: FieldGroup needs a label and a control", func() { FieldGroup("A", FieldGroupOptions{}, nil) })
}

func TestFieldGroupShakesOnFirstError(t *testing.T) {
	tt := open(t, 400, 200, func() {
		FieldGroup("Name", FieldGroupOptions{Error: func() string { return "Required" }}, func() { ui.TextInput(text("")) })
	})
	shakes(t, tt, "FieldGroup first error")
}

func TestFieldBoxDisablesItsFields(t *testing.T) {
	off, clicks := ui.NewSignal(true), 0
	tt := open(t, 400, 200, func() {
		FieldBox("Shipping", func() { ui.Button("Inside").OnClick(counts(&clicks)) }).Disabled(off)
	})
	uitest.Settles(t, tt, "FieldBox")
	shown(t, tt, "Shipping")
	click(t, tt, "Inside")
	off.Set(false)
	tt.Frame()
	click(t, tt, "Inside")
	if clicks != 1 {
		t.Errorf("%d clicks; the disabled one should not count", clicks)
	}
	uitest.Rests(t, tt, "FieldBox on")
	rejects(t, "form: FieldBox needs a legend and content", func() { FieldBox("", nop) })
}

func TestStepHeader(t *testing.T) {
	at := text("cart")
	tt := open(t, 500, 100, func() { StepHeader([]Step{{"cart", "Cart"}, {"address", "Address"}, {"pay", "Pay"}}, at) })
	shown(t, tt, "1")
	shown(t, tt, "Pay")
	uitest.Rests(t, tt, "StepHeader")
	old := shot(tt)
	at.Set("address")
	tt.Frame()
	uitest.Settles(t, tt, "StepHeader step")
	hidden(t, tt, "1")
	if shot(tt) == old {
		t.Error("the new step did not show")
	}
	uitest.Panics(t, "form: StepHeader step -1 of 3", func() { at.Set("gone") })
	at.Set("pay")
	rejects(t, "form: StepHeader step -1 of 1", func() { StepHeader([]Step{{"a", "A"}}, "b") })
	rejects(t, "form: StepHeader duplicate key a (keys must be unique)", func() { StepHeader([]Step{{"a", "A"}, {"a", "B"}}, "a") })
}

func TestSpacingFollowsTheTheme(t *testing.T) {
	dirty := ui.NewSignal(true)
	var c *ui.Context
	tt := open(t, 500, 400, func() {
		c = ui.Current()
		FormSection("Billing", FormSectionOptions{}, func() { ui.Text("one"); ui.Text("two") })
		FieldBox("Box", func() { ui.Text("in") })
		DirtyBar(dirty, nop, nop, DirtyBarOptions{})
	})
	gaps := func() (float32, float32, float32) {
		uitest.Rests(t, tt, "spacing")
		one, two := uitest.Find(t, tt, "one"), uitest.Find(t, tt, "two")
		return two.Y - one.Y - one.H, uitest.Find(t, tt, "in").X, uitest.Find(t, tt, "Unsaved changes").X
	}
	gap, in, bar := gaps()
	theme := ui.LightTheme()
	theme.Spacing = 8
	c.SetTheme(theme)
	tt.Frame()
	if g, i, b := gaps(); g != 2*gap || i-1 != 2*(in-1) || b-1 != 2*(bar-1) {
		t.Errorf("gap %v to %v, box %v to %v, bar %v to %v, want twice the space", gap, g, in, i, bar, b)
	}
}
