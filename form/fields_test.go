package form

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestInviteForm(t *testing.T) {
	emails, role, sent := list[string](), text("Member"), 0
	roles := []string{"Member", "Admin"}
	before := uitest.Baseline()
	tt, changed := show(t, 500, 400, func() ui.Element {
		return InviteForm(emails, role, roles, counts(&sent), InviteFormOptions{})
	})
	click(t, tt, "Send invites")
	tt.Key(0, ui.KeyTab)
	tt.Type("bad,")
	tt.Frame()
	heard(t, changed, 1, "a new chip")
	shown(t, tt, "Remove the addresses that are not emails.")
	click(t, tt, "Send invites")
	if sent != 0 {
		t.Fatal("sent to a bad address")
	}
	emails.Set([]string{"ada@example.com"})
	role.Set("Admin")
	tt.Frame()
	shown(t, tt, "ada@example.com")
	holds(t, tt, "Role", "Admin")
	click(t, tt, "Send invites")
	if sent != 1 {
		t.Errorf("sent %d", sent)
	}
	heard(t, changed, 0, "the app's own values")
	cues(t, before, sound.Tick, sound.Pop, sound.Send)
	rejects(t, "form: InviteForm needs emails, a role and roles", func() { InviteForm(emails, role, nil, nop, InviteFormOptions{}) })
}

func TestTypeToConfirm(t *testing.T) {
	typed, confirmed := text(""), 0
	before := uitest.Baseline()
	tt, changed := show(t, 400, 200, func() ui.Element {
		return TypeToConfirm("prod-db", typed, counts(&confirmed), TypeToConfirmOptions{})
	})
	tt.Key(0, ui.KeyTab)
	tt.Type("prod-d")
	tt.Frame()
	heard(t, changed, 1, "typing")
	click(t, tt, "Delete")
	if confirmed != 0 {
		t.Fatal("confirmed a part of the name")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Type("b")
	tt.Frame()
	click(t, tt, "Delete")
	if confirmed != 1 {
		t.Errorf("confirmed %d, typed %q", confirmed, typed.Peek())
	}
	typed.Set("x")
	tt.Frame()
	click(t, tt, "Delete")
	if confirmed != 1 {
		t.Error("the app's own text left Delete on")
	}
	cues(t, before, sound.Delete)
	rejects(t, "form: TypeToConfirm needs a name and a value", func() { TypeToConfirm("", typed, nop, TypeToConfirmOptions{}) })
}

func TestDynamicFields(t *testing.T) {
	fields := list[DynamicField]()
	before := uitest.Baseline()
	tt, changed := show(t, 500, 300, func() ui.Element {
		return DynamicFields(fields, []string{"Phone", "Website"}, DynamicFieldsOptions{})
	})
	click(t, tt, "Add field")
	click(t, tt, "Add field")
	uitest.Settles(t, tt, "DynamicFields add")
	if now := fields.Peek(); len(now) != 2 || now[0].Kind != "Phone" {
		t.Fatalf("fields %+v", now)
	}
	heard(t, changed, 2, "two fields added")
	click(t, tt, "Remove field")
	uitest.Settles(t, tt, "DynamicFields remove")
	if len(fields.Peek()) != 1 {
		t.Errorf("fields %+v", fields.Peek())
	}
	heard(t, changed, 1, "a field removed")
	cues(t, before, sound.Pop, sound.Pop, sound.Delete)
	fields.Set([]DynamicField{{Kind: "Website", Value: "example.com"}})
	tt.Frame()
	holds(t, tt, "Website", "example.com")
	heard(t, changed, 0, "the app's own fields")
	const bad = `form: DynamicFields kind "Fax" is not offered`
	rejects(t, bad, func() { DynamicFields(list(DynamicField{Kind: "Fax"}), []string{"Phone"}, DynamicFieldsOptions{}) })
	uitest.Panics(t, bad, func() { fields.Set([]DynamicField{{Kind: "Fax"}}) })
	fields.Set(nil)
	tt.Frame()
}

func TestConditionalField(t *testing.T) {
	on := ui.NewSignal(false)
	before := uitest.Baseline()
	tt, changed := show(t, 400, 200, func() ui.Element {
		return ConditionalField("Ship elsewhere", on, func() { ui.Text("Other address") })
	})
	hidden(t, tt, "Other address")
	click(t, tt, "Ship elsewhere")
	if !on.Peek() {
		t.Fatal("the click left it off")
	}
	uitest.Settles(t, tt, "ConditionalField")
	shown(t, tt, "Other address")
	heard(t, changed, 1, "a click")
	cues(t, before, sound.Toggle)
	on.Set(false)
	tt.Frame()
	uitest.Settles(t, tt, "ConditionalField closing")
	hidden(t, tt, "Other address")
	heard(t, changed, 0, "the app's own value")
}

func TestReviewStep(t *testing.T) {
	edit := ""
	before := uitest.Baseline()
	sections := []ReviewSection{
		{"contact", "Contact", []display.KeyValuePair{{ID: "name", Key: "Name", Value: "Ada"}}},
		{"shipping", "Shipping", []display.KeyValuePair{{ID: "city", Key: "City", Value: "London"}}},
	}
	tt := open(t, 400, 300, func() { ReviewStep(sections, func(id string) { edit = id }, ReviewStepOptions{}) })
	shown(t, tt, "London")
	click(t, tt, "Edit Shipping")
	if edit != "shipping" {
		t.Errorf("edit %q", edit)
	}
	cues(t, before, sound.Tap)
	rejects(t, "form: ReviewStep needs sections and an edit index", func() { ReviewStep(nil, func(string) {}, ReviewStepOptions{}) })
	rejects(t, "form: ReviewStep duplicate key contact (keys must be unique)", func() {
		ReviewStep([]ReviewSection{sections[0], sections[0]}, func(string) {}, ReviewStepOptions{})
	})
}

func TestConsent(t *testing.T) {
	agreed, went := ui.NewSignal(false), 0
	before := uitest.Baseline()
	tt, changed := show(t, 400, 200, func() ui.Element {
		return Consent("I accept the terms", agreed, counts(&went), ConsentOptions{})
	})
	click(t, tt, "Continue")
	if went != 0 {
		t.Fatal("went on without consent")
	}
	click(t, tt, "I accept the terms")
	click(t, tt, "Continue")
	if !agreed.Peek() || went != 1 {
		t.Errorf("agreed %v, went %d", agreed.Peek(), went)
	}
	heard(t, changed, 1, "a click")
	cues(t, before, sound.Toggle, sound.Tap)
	agreed.Set(false)
	tt.Frame()
	click(t, tt, "Continue")
	if went != 1 {
		t.Error("the app's own value left the button on")
	}
}

func TestScheduleField(t *testing.T) {
	at := ui.NewSignal(time.Date(2026, 3, 4, 9, 30, 0, 0, time.UTC))
	before := uitest.Baseline()
	tt, changed := show(t, 500, 200, func() ui.Element { return ScheduleField("Starts", at, ScheduleFieldOptions{}) })
	uitest.Settles(t, tt, "ScheduleField")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if v := at.Peek(); v.Hour() != 10 || v.Day() != 4 {
		t.Errorf("at %v", v)
	}
	heard(t, changed, 1, "a key")
	cues(t, before, sound.Select)
	old := shot(tt)
	at.Set(at.Peek().AddDate(0, 0, 3))
	tt.Frame()
	uitest.Rests(t, tt, "ScheduleField moved")
	if shot(tt) == old {
		t.Error("the app's own date did not show")
	}
	heard(t, changed, 0, "the app's own date")
}

func TestNumberRange(t *testing.T) {
	low, high := ui.NewSignal(2.0), ui.NewSignal(4.0)
	before := uitest.Baseline()
	tt, changed := show(t, 500, 200, func() ui.Element {
		return NumberRange("Price", low, high, 0, 10, 1, NumberRangeOptions{})
	})
	uitest.Settles(t, tt, "NumberRange")
	tt.Key(0, ui.KeyTab)
	for range 4 {
		tt.Key(0, ui.KeyUp)
	}
	tt.Frame()
	if low.Peek() != 6 || high.Peek() != 6 {
		t.Errorf("low %v, high %v", low.Peek(), high.Peek())
	}
	heard(t, changed, 4, "four keys")
	cues(t, before, sound.Tick, sound.Tick, sound.Tick, sound.Tick)
	low.Set(3)
	tt.Frame()
	holds(t, tt, "From", "3")
	holds(t, tt, "To", "6")
	heard(t, changed, 0, "the app's own value")
	uitest.Panics(t, `form: NumberRange "Price" needs 0 <= low 8 <= high 6 <= 10`, func() { low.Set(8) })
	low.Set(3)
	bad := func(low, high, lo, hi, step float64) func() {
		return func() { NumberRange("P", ui.NewSignal(low), ui.NewSignal(high), lo, hi, step, NumberRangeOptions{}) }
	}
	rejects(t, `form: NumberRange "P" needs values and finite lo < hi, step > 0`, bad(2, 4, 0, 10, math.NaN()))
	rejects(t, `form: NumberRange "P" needs 0 <= low 8 <= high 2 <= 10`, bad(8, 2, 0, 10, 1))
	rejects(t, `form: NumberRange "P" needs values and finite lo < hi, step > 0`, bad(2, 4, 5, 5, 1))
}

type guest struct{ Name string }

// guests is a Repeater of names.
func guests(all *ui.Signal[[]guest]) ui.Element {
	return Repeater(all, func(i func() int, g *ui.Signal[guest]) {
		name := text(g.Peek().Name)
		ui.Watch(g.Get, func(v, _ guest) { name.Set(v.Name) })
		ui.TextInput(name).OnChange(func() { g.Set(guest{name.Peek()}) }).
			Label(func() string { return fmt.Sprintf("Guest %d", i()+1) })
	}, RepeaterOptions{})
}

func TestRepeater(t *testing.T) {
	all := list[guest]()
	before := uitest.Baseline()
	tt, changed := show(t, 500, 400, func() ui.Element { return guests(all) })
	click(t, tt, "Add another")
	heard(t, changed, 1, "a group added")
	typeInto(t, tt, "Guest 1", "Ada")
	heard(t, changed, 1, "typing in a group")
	click(t, tt, "Add another")
	typeInto(t, tt, "Guest 2", "Bob")
	click(t, tt, "Remove group 1")
	uitest.Settles(t, tt, "Repeater")
	if now := all.Peek(); len(now) != 1 || now[0].Name != "Bob" {
		t.Errorf("guests %+v", now)
	}
	holds(t, tt, "Guest 1", "Bob")
	if _, ok := tt.AccessNamed("Guest 2"); ok {
		t.Error("the second group kept its number")
	}
	cues(t, before, sound.Pop, sound.Pop, sound.Delete)
	heard(t, changed, 3, "a group added, typed in and removed")
	all.Set([]guest{{"Eve"}})
	tt.Frame()
	holds(t, tt, "Guest 1", "Eve")
	heard(t, changed, 0, "the app's own items")
	rejects(t, "form: Repeater needs items and a group", func() { Repeater(all, nil, RepeaterOptions{}) })
}

func TestRepeaterKeepsTheFocusOfARow(t *testing.T) {
	all := list(guest{"Ada"}, guest{"Bob"})
	tt := open(t, 500, 400, func() { guests(all) })
	typeInto(t, tt, "Guest 2", "")
	made := len(tt.Remakes())
	tt.Type("by")
	tt.Frame()
	if !tt.Focused("Guest 2") || len(all.Peek()[1].Name) != 5 {
		t.Errorf("typing left the row: %+v", all.Peek())
	}
	if now := len(tt.Remakes()); now != made {
		t.Errorf("typing remade %d rows", now-made)
	}
}

func TestRepeaterTakesNaN(t *testing.T) {
	nan := math.NaN()
	all := list(nan, 1)
	var own []*ui.Signal[float64]
	tt, changed := show(t, 500, 400, func() ui.Element {
		return Repeater(all, func(_ func() int, v *ui.Signal[float64]) { own = append(own, v) }, RepeaterOptions{})
	})
	tt.Frame()
	heard(t, changed, 0, "NaN from the app")
	own[1].Set(nan)
	tt.Frame()
	if now := all.Peek(); !math.IsNaN(now[1]) {
		t.Errorf("NaN from a group: %v", now)
	}
	heard(t, changed, 1, "NaN from a group")
	all.Set([]float64{2, nan})
	tt.Frame()
	if v := own[0].Peek(); v != 2 {
		t.Errorf("the app's 2 shows as %v", v)
	}
	own[0].Set(3)
	tt.Frame()
	if now := all.Peek(); now[0] != 3 {
		t.Errorf("an edit after the app's own: %v", now)
	}
	heard(t, changed, 1, "an edit after the app's own")
}

func TestQuestionBlock(t *testing.T) {
	answer := text("")
	tt, changed := show(t, 400, 200, func() ui.Element {
		return QuestionBlock("What did you build?", answer, QuestionBlockOptions{Hint: "One line is fine."})
	})
	uitest.Settles(t, tt, "QuestionBlock")
	shown(t, tt, "One line is fine.")
	tt.Key(0, ui.KeyTab)
	tt.Type("A form kit")
	tt.Frame()
	if answer.Peek() != "A form kit" {
		t.Errorf("answer %q", answer.Peek())
	}
	heard(t, changed, 1, "typing")
	answer.Set("abc")
	tt.Frame()
	shown(t, tt, "3/280")
	heard(t, changed, 0, "the app's own answer")
	rejects(t, "form: QuestionBlock needs a prompt, an answer and a limit of 0 or more", func() {
		QuestionBlock("Q", answer, QuestionBlockOptions{Max: -1})
	})
}

func TestFormResult(t *testing.T) {
	outcome, acted := ui.NewSignal(Pending), 0
	before := uitest.Baseline()
	tt := open(t, 400, 400, func() {
		FormResult(outcome.Get, counts(&acted), FormResultOptions{}, func() { ui.Text("the form") })
	})
	shown(t, tt, "the form")
	outcome.Set(Failed)
	tt.Frame()
	uitest.Settles(t, tt, "FormResult failed")
	shown(t, tt, "We could not send it. Try again.")
	click(t, tt, "Retry")
	outcome.Set(Succeeded)
	tt.Frame()
	uitest.Settles(t, tt, "FormResult sent")
	hidden(t, tt, "the form")
	click(t, tt, "Done")
	if acted != 2 {
		t.Errorf("acted %d", acted)
	}
	cues(t, before, sound.Error, sound.Tap, sound.Success, sound.Tap)
	const bad = "form: FormResult needs content and a known outcome, not 9"
	rejects(t, bad, func() { FormResult(func() Outcome { return 9 }, nop, FormResultOptions{}, nop) })
	uitest.Panics(t, bad, func() { outcome.Set(9) })
	outcome.Set(Pending)
}
