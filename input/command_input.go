package input

import "github.com/egoist/mygo/ui"

// CommandInput opens / commands and inserts a choice.
func CommandInput(label string, value *ui.Signal[string], commands []string) ui.Element {
	return triggerInput(label, value, commands, "/", "CommandInput")
}
