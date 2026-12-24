package gallery

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/egoist/mygo/ui"
)

var inputEntries = []Entry{
	{191, "TextField", "input", "Label, input, help and a shaking error.", demoTextField},
	{192, "AutoTextArea", "input", "Text area growing with its lines.", demoAutoTextArea},
	{193, "PasswordField", "input", "Masked input with reveal and strength.", demoPasswordField},
	{194, "SearchInput", "input", "Search icon, clear button and Escape.", demoSearchInput},
	{195, "EmailField", "input", "Email validation when focus leaves.", demoEmailField},
	{196, "URLField", "input", "Fixed scheme prefix and host validation.", demoURLField},
	{197, "PhoneField", "input", "Grouped digits with a country prefix.", demoPhoneField},
	{198, "NumberField", "input", "Number arrows, keys and rolling digits.", demoNumberField},
	{199, "CurrencyField", "input", "Currency prefix and cents on blur.", demoCurrencyField},
	{200, "PercentField", "input", "Percent suffix clamped from zero to 100.", demoPercentField},
	{201, "UnitField", "input", "Number with a cross-fading unit select.", demoUnitField},
	{202, "OTPInput", "input", "Digit boxes with paste and completion.", demoOTPInput},
	{203, "PinInput", "input", "Masked digit boxes with popping dots.", demoPinInput},
	{204, "TagInput", "input", "Enter or comma adds a chip; Backspace removes.", demoTagInput},
	{205, "MentionInput", "input", "@ suggestions insert a mention.", demoMentionInput},
	{206, "CommandInput", "input", "/ commands insert a choice.", demoCommandInput},
	{207, "InlineEdit", "input", "Text edits inline; Enter saves, Escape cancels.", demoInlineEdit},
	{208, "EditableTitle", "input", "Heading-sized inline edit.", demoEditableTitle},
	{209, "Suggest", "input", "Styled suggestions filtering as you type.", demoSuggest},
	{210, "ComboField", "input", "Styled combobox with a scaling popup.", demoComboField},
	{211, "MultiCombo", "input", "Combobox adding removable chips.", demoMultiCombo},
	{212, "AddressField", "input", "Street, city, region and postal rows.", demoAddressField},
	{213, "NameField", "input", "Given and family name in one row.", demoNameField},
	{214, "CardNumberField", "input", "Card digits grouped with a brand icon.", demoCardNumberField},
	{215, "ExpiryField", "input", "MM/YY formatting and validation.", demoExpiryField},
	{216, "CVCField", "input", "Three or four masked digits.", demoCVCField},
	{217, "IBANField", "input", "IBAN grouped by four with checksum validation.", demoIBANField},
	{218, "SlugField", "input", "Slug derived from a title until locked or edited.", demoSlugField},
}

func init() { register(inputEntries...) }

// changeCount logs how many edits a field has had.
func changeCount(log func(string)) func() {
	n := 0
	return func() {
		n++
		log(fmt.Sprintf("changes: %d", n))
	}
}

func demoTextField(log func(string)) {
	value := ui.NewSignal("")
	input.TextField("Email", value, input.TextFieldOptions{Placeholder: "name@example.com", Help: "We never share it."}).
		OnChange(changeCount(log))
}

func demoAutoTextArea(log func(string)) {
	value := ui.NewSignal("")
	input.AutoTextArea(value, input.AutoTextAreaOptions{Placeholder: "Write a note"}).OnChange(changeCount(log))
}

func demoPasswordField(log func(string)) {
	value := ui.NewSignal("")
	input.PasswordField("Password", value, input.PasswordFieldOptions{}).OnChange(changeCount(log))
}

func demoSearchInput(log func(string)) {
	value := ui.NewSignal("")
	input.SearchInput(value, input.SearchInputOptions{}).OnChange(changeCount(log))
}

func demoEmailField(log func(string)) {
	value := ui.NewSignal("")
	input.EmailField("Email", value, input.EmailFieldOptions{}).OnChange(changeCount(log))
}

func demoURLField(log func(string)) {
	value := ui.NewSignal("")
	input.URLField("Site", value, input.URLFieldOptions{Placeholder: "example.com"}).OnChange(changeCount(log))
}

func demoPhoneField(log func(string)) {
	value := ui.NewSignal("")
	input.PhoneField("Phone", value, input.PhoneFieldOptions{}).OnChange(changeCount(log))
}

func demoNumberField(log func(string)) {
	value := ui.NewSignal(4.0)
	input.NumberField("Copies", value, input.NumberFieldOptions{}).
		OnChange(func() { log(fmt.Sprintf("copies: %.0f", value.Peek())) })
}

func demoCurrencyField(log func(string)) {
	value := ui.NewSignal(12.34)
	input.CurrencyField("Price", value, input.CurrencyFieldOptions{}).OnChange(changeCount(log))
}

func demoPercentField(log func(string)) {
	value := ui.NewSignal(42.0)
	input.PercentField("Progress", value).OnChange(changeCount(log))
}

func demoUnitField(log func(string)) {
	value := ui.NewSignal(2.0)
	unit := ui.NewSignal("kg")
	input.UnitField("Weight", value, unit, []string{"g", "kg"}, input.UnitFieldOptions{}).
		OnChange(func() { log(fmt.Sprintf("value: %.0f", value.Peek())) })
}

func demoOTPInput(log func(string)) {
	value := ui.NewSignal("")
	input.OTPInput(value, 4, input.OTPInputOptions{}).
		OnChange(func() { log(fmt.Sprintf("digits: %d", len(value.Peek()))) })
}

func demoPinInput(log func(string)) {
	value := ui.NewSignal("")
	input.PinInput(value, 4, input.PinInputOptions{}).
		OnChange(func() { log(fmt.Sprintf("digits: %d", len(value.Peek()))) })
}

func demoTagInput(log func(string)) {
	tags := ui.NewSignalFunc([]string{"ui"}, slices.Equal)
	draft := ui.NewSignal("")
	input.TagInput(tags, draft, input.TagInputOptions{}).
		OnChange(func() { log(fmt.Sprintf("tags: %d", len(tags.Peek()))) })
}

func demoMentionInput(log func(string)) {
	value := ui.NewSignal("")
	input.MentionInput("Comment", value, []string{"Ada", "Grace"}).OnChange(changeCount(log))
}

func demoCommandInput(log func(string)) {
	value := ui.NewSignal("")
	input.CommandInput("Command", value, []string{"delete", "duplicate"}).OnChange(changeCount(log))
}

func demoInlineEdit(log func(string)) {
	value := ui.NewSignal("Draft title")
	input.InlineEdit(value, input.InlineEditOptions{}).OnChange(func() { log("saved") })
}

func demoEditableTitle(log func(string)) {
	value := ui.NewSignal("Quarterly plan")
	input.EditableTitle(value, input.EditableTitleOptions{}).OnChange(func() { log("saved") })
}

func demoSuggest(log func(string)) {
	value := ui.NewSignal("")
	input.Suggest("Fruit", value, []string{"Apple", "Pear"}).OnChange(func() { log("changed") })
}

func demoComboField(log func(string)) {
	selected := ui.NewSignal("One")
	input.ComboField("Choice", selected, []string{"One", "Two"}).OnChange(func() { log("selected") })
}

func demoMultiCombo(log func(string)) {
	chosen := ui.NewSignalFunc([]string(nil), slices.Equal)
	input.MultiCombo("Choose", chosen, []string{"One", "Two"}).
		OnChange(func() { log(fmt.Sprintf("items: %d", len(chosen.Peek()))) })
}

func demoAddressField(log func(string)) {
	value := ui.NewSignal(input.Address{})
	input.AddressField(value, input.AddressFieldOptions{}).OnChange(changeCount(log))
}

func demoNameField(log func(string)) {
	given := ui.NewSignal("")
	family := ui.NewSignal("")
	input.NameField(given, family, input.NameFieldOptions{}).OnChange(changeCount(log))
}

func demoCardNumberField(log func(string)) {
	value := ui.NewSignal("")
	input.CardNumberField(value, input.CardNumberFieldOptions{}).OnChange(changeCount(log))
}

func demoExpiryField(log func(string)) {
	value := ui.NewSignal("")
	input.ExpiryField(value, input.ExpiryFieldOptions{}).OnChange(changeCount(log))
}

func demoCVCField(log func(string)) {
	value := ui.NewSignal("")
	input.CVCField(value, input.CVCFieldOptions{}).OnChange(changeCount(log))
}

func demoIBANField(log func(string)) {
	value := ui.NewSignal("")
	input.IBANField(value, input.IBANFieldOptions{}).OnChange(changeCount(log))
}

func demoSlugField(log func(string)) {
	title := "My First Post"
	slug := ui.NewSignal("")
	locked := ui.NewSignal(false)
	input.SlugField(title, slug, locked, input.SlugFieldOptions{}).
		OnChange(func() { log(fmt.Sprintf("locked: %v", locked.Peek())) })
}
