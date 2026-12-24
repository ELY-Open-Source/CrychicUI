package gallery

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestInputDemosLog(t *testing.T) {
	type act func(*ui.Tester) error
	do := func(acts ...act) act {
		return func(tt *ui.Tester) error {
			var errs []error
			for _, a := range acts {
				errs = append(errs, a(tt))
				tt.Advance(500 * time.Millisecond)
			}
			return errors.Join(errs...)
		}
	}
	click := func(label string) act { return func(tt *ui.Tester) error { return tt.Click(label) } }
	key := func(k ui.Key) act { return func(tt *ui.Tester) error { tt.Key(0, k); return nil } }
	choose := func(item string) act { return func(tt *ui.Tester) error { return tt.ChooseMenuItem(item) } }
	write := func(s string) act { return func(tt *ui.Tester) error { tt.Type(s); return nil } }
	typed := func(s string) act { return do(key(ui.KeyTab), write(s)) }
	draw := func(tt *ui.Tester) error {
		tt.Press(ui.Point{X: 40, Y: 40}, 0)
		tt.MoveTo(ui.Point{X: 120, Y: 90})
		tt.Release(ui.Point{X: 120, Y: 90})
		return nil
	}
	acts := map[string]struct {
		do   act
		want string
	}{
		"TextField":       {do(typed("a"), write("b")), "changes: 1|changes: 2"},
		"AutoTextArea":    {typed("a"), "changes: 1"},
		"PasswordField":   {typed("a"), "changes: 1"},
		"SearchInput":     {do(typed("a"), click("Clear search")), "changes: 1|changes: 2"},
		"EmailField":      {typed("a"), "changes: 1"},
		"URLField":        {typed("a"), "changes: 1"},
		"PhoneField":      {typed("5"), "changes: 1"},
		"NumberField":     {click("Increase Copies"), "copies: 5"},
		"CurrencyField":   {do(key(ui.KeyTab), key(ui.KeyUp)), "changes: 1"},
		"PercentField":    {do(key(ui.KeyTab), key(ui.KeyUp)), "changes: 1"},
		"UnitField":       {click("Increase"), "value: 3"},
		"OTPInput":        {typed("12"), "digits: 2"},
		"PinInput":        {typed("12"), "digits: 2"},
		"TagInput":        {do(typed("go"), key(ui.KeyEnter), write("now,")), "tags: 1|tags: 2|tags: 3"},
		"MentionInput":    {do(typed("@A"), click("Ada")), "changes: 1|changes: 2"},
		"CommandInput":    {do(typed("/de"), click("delete")), "changes: 1|changes: 2"},
		"InlineEdit":      {do(click("Draft title"), write("x"), key(ui.KeyEnter)), "saved"},
		"EditableTitle":   {do(click("Quarterly plan"), write("x"), key(ui.KeyEnter)), "saved"},
		"Suggest":         {do(typed("A"), click("Apple")), "changed|changed"},
		"ComboField":      {do(click("Choice"), click("Two")), "selected"},
		"MultiCombo":      {do(click("Choose"), click("Two")), "items: 1"},
		"AddressField":    {typed("a"), "changes: 1"},
		"NameField":       {typed("a"), "changes: 1"},
		"CardNumberField": {typed("4"), "changes: 1"},
		"ExpiryField":     {typed("1"), "changes: 1"},
		"CVCField":        {typed("1"), "changes: 1"},
		"IBANField":       {typed("D"), "changes: 1"},
		"SlugField":       {click("Lock Slug"), "locked: true"},
		"CountedField":    {typed("a"), "changes: 1"},
		"AdornedField":    {typed("a"), "changes: 1"},
		"ClearableField":  {do(typed("a"), click("Clear Name")), "changes: 1|changes: 2"},
		"FloatingLabel":   {typed("a"), "changes: 1"},
		"UnderlineField":  {typed("a"), "changes: 1"},
		"FilledField":     {typed("a"), "changes: 1"},
		"JSONField":       {typed("a"), "changes: 1"},
		"RegexField":      {typed("b"), "changes: 1"},
		"KeyValueField":   {do(click("Add row"), click("Remove row")), "rows: 2|rows: 1"},
		"ListField":       {do(click("Add item"), typed("b")), "items: 2|items: 2"},
		"FilterSearch":    {do(typed("a"), click("UI")), "selected: 0|selected: 1"},
		"SearchHistory":   {do(typed("a"), key(ui.KeyEnter), click("Remove a")), "history: 0|history: 1|history: 0"},
		"DebouncedSearch": {typed("a"), "reported|reported"},
		"VerifyField":     {do(typed("1"), click("Send code")), "changes: 1|changes: 2"},
		"SignaturePad":    {do(draw, click("Clear signature")), "strokes: 1|strokes: 2"},
		"RichEditor":      {click("Bold"), "changes: 1"},
		"MarkdownEditor":  {typed("a"), "changes: 1"},
		"NoteInput":       {typed("a"), "changes: 1"},
		"QuantityInput":   {do(click("Increase Items"), click("Decrease Items")), "value: 2|value: 1"},
		"IPField":         {typed("1"), "changes: 1"},
		"PortField":       {typed("808"), "value: 808"},
		"MaskedField":     {typed("1"), "changes: 1"},
		"TemplateField":   {do(typed("a"), click("Insert variable"), choose("name")), "changes: 1|changes: 2"},
		"AutosizeInput":   {typed("a"), "changes: 1"},
		"InputGroup":      {do(typed("a"), click("Connect")), "changes: 1|connect"},
		"FileNameField":   {typed("a"), "changes: 1"},
		"ConfirmPassword": {typed("a"), "changes: 1"},
	}
	ran := 0
	for _, e := range Entries() {
		if e.Category != "input" {
			continue
		}
		t.Run(e.Name, func(t *testing.T) {
			ran++
			var logs []string
			tt := uitest.Open(t, func() { e.Demo(func(l string) { logs = append(logs, l) }) }, 480, 600)
			tt.Advance(time.Second)
			if err := do(acts[e.Name].do)(tt); err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(logs, "|"); got != acts[e.Name].want {
				t.Errorf("logs %q, want %q", got, acts[e.Name].want)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}
