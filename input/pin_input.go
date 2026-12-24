package input

import "github.com/egoist/mygo/ui"

// PinInputOptions tune a PinInput.
type PinInputOptions struct {
	// Label names the hidden input.
	Label string
}

// PinInput is masked digit boxes with popping dots.
func PinInput(value *ui.Signal[string], length int, o PinInputOptions) ui.Element {
	def(&o.Label, "PIN")
	return codeInput(o.Label, value, length, true, false)
}
