package gallery

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
)

var inputEntries2 = []Entry{
	{219, "CountedField", "input", "Character counter warning near its limit.", demoCountedField},
	{220, "AdornedField", "input", "Prefix and suffix slots with focus tint.", demoAdornedField},
	{221, "ClearableField", "input", "Clear button appears with text.", demoClearableField},
	{222, "FloatingLabel", "input", "Label floats above on focus or value.", demoFloatingLabel},
	{223, "UnderlineField", "input", "Underline grows from center on focus.", demoUnderlineField},
	{224, "FilledField", "input", "Filled surface field with animated color.", demoFilledField},
	{225, "JSONField", "input", "JSON text area with validation.", demoJSONField},
	{226, "RegexField", "input", "Pattern with a match count.", demoRegexField},
	{227, "KeyValueField", "input", "Key and value rows with add and remove.", demoKeyValueField},
	{228, "ListField", "input", "String rows with add and remove.", demoListField},
	{229, "FilterSearch", "input", "Search with toggleable filter chips.", demoFilterSearch},
	{230, "SearchHistory", "input", "Recent searches below the input.", demoSearchHistory},
	{231, "DebouncedSearch", "input", "Reports a query after a pause.", demoDebouncedSearch},
	{232, "VerifyField", "input", "Send code counts down before resend.", demoVerifyField},
	{233, "SignaturePad", "input", "Pointer strokes with a clear action.", demoSignaturePad},
	{234, "RichEditor", "input", "Rich text editor with a styled toolbar.", demoRichEditor},
	{235, "MarkdownEditor", "input", "Edit and preview panes with cross-fades.", demoMarkdownEditor},
	{236, "NoteInput", "input", "Borderless large text area.", demoNoteInput},
	{237, "QuantityInput", "input", "Minus, rolling value and plus.", demoQuantityInput},
	{238, "IPField", "input", "Four octets with range validation.", demoIPField},
	{239, "PortField", "input", "Port from 1 through 65535.", demoPortField},
	{240, "MaskedField", "input", "Digits filling a mask.", demoMaskedField},
	{241, "TemplateField", "input", "Variable tokens inserted from a menu.", demoTemplateField},
	{242, "AutosizeInput", "input", "Single-line input following its text width.", demoAutosizeInput},
	{243, "InputGroup", "input", "Attached inputs and an action sharing borders.", demoInputGroup},
	{244, "FileNameField", "input", "Name editing with a fixed extension.", demoFileNameField},
	{245, "ConfirmPassword", "input", "Two masked fields with a match mark.", demoConfirmPassword},
}

func init() { register(inputEntries2...) }

func demoCountedField(log func(string)) {
	value := ui.NewSignal("")
	input.CountedField("Bio", value, input.CountedFieldOptions{Max: 40}).OnChange(changeCount(log))
}

func demoAdornedField(log func(string)) {
	value := ui.NewSignal("")
	input.AdornedField("Amount", value, func() { ui.Text("$") }, func() { ui.Text("USD") }, input.AdornedFieldOptions{}).
		OnChange(changeCount(log))
}

func demoClearableField(log func(string)) {
	value := ui.NewSignal("")
	input.ClearableField("Name", value, input.ClearableFieldOptions{}).OnChange(changeCount(log))
}

func demoFloatingLabel(log func(string)) {
	value := ui.NewSignal("")
	input.FloatingLabel("Email", value, input.FloatingLabelOptions{}).OnChange(changeCount(log))
}

func demoUnderlineField(log func(string)) {
	value := ui.NewSignal("")
	input.UnderlineField("Name", value, input.UnderlineFieldOptions{}).OnChange(changeCount(log))
}

func demoFilledField(log func(string)) {
	value := ui.NewSignal("")
	input.FilledField("Name", value, input.FilledFieldOptions{}).OnChange(changeCount(log))
}

func demoJSONField(log func(string)) {
	value := ui.NewSignal(`{"name":"Crychic"}`)
	input.JSONField(value, input.JSONFieldOptions{}).OnChange(changeCount(log))
}

func demoRegexField(log func(string)) {
	pattern := ui.NewSignal("a+")
	input.RegexField(pattern, "aa ba", input.RegexFieldOptions{}).OnChange(changeCount(log))
}

func demoKeyValueField(log func(string)) {
	rows := ui.NewSignalFunc([]input.KeyValueRow{{Key: "host", Value: "localhost"}}, slices.Equal)
	input.KeyValueField(rows, input.KeyValueFieldOptions{}).
		OnChange(func() { log(fmt.Sprintf("rows: %d", len(rows.Peek()))) })
}

func demoListField(log func(string)) {
	items := ui.NewSignalFunc([]string{"First"}, slices.Equal)
	input.ListField("Items", items, input.ListFieldOptions{}).
		OnChange(func() { log(fmt.Sprintf("items: %d", len(items.Peek()))) })
}

func demoFilterSearch(log func(string)) {
	query := ui.NewSignal("")
	selected := ui.NewSignalFunc([]string(nil), slices.Equal)
	input.FilterSearch(query, []string{"UI", "Docs"}, selected, input.FilterSearchOptions{}).
		OnChange(func() { log(fmt.Sprintf("selected: %d", len(selected.Peek()))) })
}

func demoSearchHistory(log func(string)) {
	query := ui.NewSignal("")
	history := ui.NewSignalFunc([]string(nil), slices.Equal)
	input.SearchHistory(query, history, input.SearchHistoryOptions{}).
		OnChange(func() { log(fmt.Sprintf("history: %d", len(history.Peek()))) })
}

func demoDebouncedSearch(log func(string)) {
	query := ui.NewSignal("")
	reported := ui.NewSignal("")
	input.DebouncedSearch("Search", query, reported, input.DebouncedSearchOptions{}).
		OnChange(func() { log("reported") })
}

func demoVerifyField(log func(string)) {
	code := ui.NewSignal("")
	input.VerifyField("Code", code, input.VerifyFieldOptions{}).OnChange(changeCount(log))
}

func demoSignaturePad(log func(string)) {
	changes := 0
	input.SignaturePad(input.SignaturePadOptions{}).OnChange(func() {
		changes++
		log(fmt.Sprintf("strokes: %d", changes))
	})
}

func demoRichEditor(log func(string)) {
	doc := richtext.NewDocument(richtext.NewText("Hello"))
	input.RichEditor(doc).OnChange(changeCount(log))
}

func demoMarkdownEditor(log func(string)) {
	source := ui.NewSignal("# Hello")
	input.MarkdownEditor(source, input.MarkdownEditorOptions{}).OnChange(changeCount(log))
}

func demoNoteInput(log func(string)) {
	value := ui.NewSignal("")
	input.NoteInput(value, "Write a note").OnChange(changeCount(log))
}

func demoQuantityInput(log func(string)) {
	value := ui.NewSignal(1)
	input.QuantityInput("Items", value, input.QuantityInputOptions{}).
		OnChange(func() { log(fmt.Sprintf("value: %d", value.Peek())) })
}

func demoIPField(log func(string)) {
	value := ui.NewSignal("")
	input.IPField(value, input.IPFieldOptions{}).OnChange(changeCount(log))
}

func demoPortField(log func(string)) {
	value := ui.NewSignal(8080)
	input.PortField("Port", value, input.PortFieldOptions{}).
		OnChange(func() { log(fmt.Sprintf("value: %d", value.Peek())) })
}

func demoMaskedField(log func(string)) {
	value := ui.NewSignal("")
	input.MaskedField("Serial", value, "###-##", input.MaskedFieldOptions{}).OnChange(changeCount(log))
}

func demoTemplateField(log func(string)) {
	value := ui.NewSignal("Hello ")
	input.TemplateField("Template", value, []string{"name", "date"}, input.TemplateFieldOptions{}).
		OnChange(changeCount(log))
}

func demoAutosizeInput(log func(string)) {
	value := ui.NewSignal("")
	input.AutosizeInput(value, input.AutosizeInputOptions{Placeholder: "Name"}).OnChange(changeCount(log))
}

func demoInputGroup(log func(string)) {
	host := ui.NewSignal("")
	port := ui.NewSignal("")
	input.InputGroup([]string{"Host", "Port"}, []*ui.Signal[string]{host, port}, "Connect", func() { log("connect") }).
		OnChange(changeCount(log))
}

func demoFileNameField(log func(string)) {
	name := ui.NewSignal("")
	input.FileNameField("File", name, "pdf", input.FileNameFieldOptions{}).OnChange(changeCount(log))
}

func demoConfirmPassword(log func(string)) {
	password := ui.NewSignal("")
	confirm := ui.NewSignal("")
	input.ConfirmPassword(password, confirm, input.ConfirmPasswordOptions{}).OnChange(changeCount(log))
}
