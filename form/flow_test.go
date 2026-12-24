package form

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestInlineForm(t *testing.T) {
	value, sent := text(""), 0
	before := uitest.Baseline()
	tt, changed := show(t, 400, 100, func() ui.Element {
		return InlineForm("Email", value, counts(&sent), InlineFormOptions{})
	})
	click(t, tt, "Submit")
	typeInto(t, tt, "Email", "  ")
	click(t, tt, "Submit")
	if sent != 0 {
		t.Fatal("blank value was sent")
	}
	cues(t, before)
	heard(t, changed, 1, "typing spaces")
	typeInto(t, tt, "Email", "ada@example.com")
	heard(t, changed, 1, "typing")
	click(t, tt, "Submit")
	if sent != 1 {
		t.Fatalf("sent %d times", sent)
	}
	cues(t, before, sound.Send)
	value.Set("bob")
	tt.Frame()
	holds(t, tt, "Email", "bob")
	heard(t, changed, 0, "the app's own text")
	rejects(t, "form: InlineForm needs a label and a value", func() { InlineForm("", value, nop, InlineFormOptions{}) })
	rejects(t, `form: InlineForm "A" requires non-nil onSend`, func() { InlineForm("A", value, nil, InlineFormOptions{}) })
}

func TestSendHandsTheFocusOn(t *testing.T) {
	value, sent := text("hi"), 0
	tt := open(t, 400, 100, func() {
		InlineForm("Note", value, func() { sent++; value.Set("") }, InlineFormOptions{})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if sent != 1 || !tt.Focused("Note") {
		t.Errorf("sent %d, the field has the focus: %v", sent, tt.Focused("Note"))
	}
}

func TestWizard(t *testing.T) {
	at, finished := text("a"), 0
	steps := []Step{{"a", "One"}, {"b", "Two"}}
	before := uitest.Baseline()
	tt, changed := show(t, 500, 300, func() ui.Element {
		return Wizard(steps, at, func(id string) { ui.Text("page " + id) }, counts(&finished), WizardOptions{})
	})
	shown(t, tt, "page a")
	click(t, tt, "Next")
	uitest.Settles(t, tt, "Wizard")
	if at.Peek() != "b" || !tt.HasText("page b") || tt.HasText("page a") {
		t.Fatalf("at %q, texts %q", at.Peek(), tt.Texts())
	}
	heard(t, changed, 1, "Next")
	click(t, tt, "Finish")
	if finished != 1 {
		t.Errorf("finished %d", finished)
	}
	click(t, tt, "Back")
	uitest.Settles(t, tt, "Wizard back")
	if at.Peek() != "a" || !tt.HasText("page a") {
		t.Errorf("back went to %q", at.Peek())
	}
	heard(t, changed, 1, "Back")
	cues(t, before, sound.Tap, sound.Success, sound.Tap)
	at.Set("b")
	tt.Frame()
	uitest.Settles(t, tt, "Wizard set")
	shown(t, tt, "page b")
	shown(t, tt, "Finish")
	heard(t, changed, 0, "the app's own step")
	rejects(t, "form: Wizard needs a current step and pages", func() { Wizard(steps[:1], at, nil, nop, WizardOptions{}) })
}

func TestWizardKeepsTheFocus(t *testing.T) {
	at := text("a")
	tt := open(t, 500, 300, func() {
		Wizard([]Step{{"a", "One"}, {"b", "Two"}}, at, func(string) {}, nop, WizardOptions{})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if at.Peek() != "b" || !tt.Focused("Finish") {
		t.Errorf("at %q, Finish has the focus: %v", at.Peek(), tt.Focused("Finish"))
	}
	if err := tt.Focus("Back"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if at.Peek() != "a" || !tt.Focused("Next") {
		t.Errorf("at %q, Next has the focus: %v", at.Peek(), tt.Focused("Next"))
	}
}

func TestSurvey(t *testing.T) {
	answers := ui.NewSignalFunc(map[string]string{}, nil)
	qs := []Question{{"indent", "Tabs or spaces?", []Answer{{"tabs", "Tabs"}, {"spaces", "Spaces"}}},
		{"look", "Light or dark?", []Answer{{"light", "Light"}, {"dark", "Dark"}}}}
	backs := 0
	before := uitest.Baseline()
	tt, changed := show(t, 400, 300, func() ui.Element { return Survey(qs, answers, SurveyOptions{OnBack: counts(&backs)}) })
	shown(t, tt, "1 of 2")
	click(t, tt, "Spaces")
	uitest.Settles(t, tt, "Survey")
	if answers.Peek()["indent"] != "spaces" || !tt.HasText("Light or dark?") || tt.HasText("Tabs or spaces?") {
		t.Fatalf("answers %v, texts %q", answers.Peek(), tt.Texts())
	}
	heard(t, changed, 1, "an answer")
	click(t, tt, "Back")
	uitest.Settles(t, tt, "Survey back")
	shown(t, tt, "Tabs or spaces?")
	if backs != 1 {
		t.Errorf("back reported %d times", backs)
	}
	click(t, tt, "Spaces")
	heard(t, changed, 0, "the same answer")
	click(t, tt, "Dark")
	uitest.Settles(t, tt, "Survey end")
	shown(t, tt, "Thanks for your answers.")
	if answers.Peek()["look"] != "dark" {
		t.Errorf("answers %v", answers.Peek())
	}
	cues(t, before, sound.Select, sound.Tap, sound.Select, sound.Select)
	given := func(id, a string) func() {
		return func() { Survey(qs, ui.NewSignalFunc(map[string]string{id: a}, nil), SurveyOptions{}) }
	}
	rejects(t, "form: Survey needs questions and one answer slot each", given("food", "tabs"))
	rejects(t, "form: Survey question 0 is malformed", given("indent", "dark"))
}

func TestSurveyShowsTheAppsAnswer(t *testing.T) {
	answers := ui.NewSignalFunc(map[string]string(nil), nil)
	tt := open(t, 400, 300, func() {
		Survey([]Question{{"q", "Sure?", []Answer{{"y", "Yes"}, {"n", "No"}}}}, answers, SurveyOptions{})
	})
	answers.Set(map[string]string{"q": "n"})
	tt.Frame()
	no, _ := tt.AccessNamed("No")
	yes, _ := tt.AccessNamed("Yes")
	if !no.Checked || yes.Checked {
		t.Errorf("No %+v, Yes %+v", no, yes)
	}
}
