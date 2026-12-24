package navigation

import "github.com/egoist/mygo/ui"

// UnderlineTabs are tabs whose underline slides to the chosen one.
func UnderlineTabs(label string, names []string, active *ui.Signal[string]) ui.Element {
	tabs("UnderlineTabs", label, names, active)
	parts, slide := tabRow("UnderlineTabs", label, names, active), slides()
	return parts.List.BaseStyle(tabsBase).Children(func() {
		for _, name := range names {
			underlined(parts.Tab(), name, func() bool { return active.Get() == name }, slide, nil)
		}
	})
}
