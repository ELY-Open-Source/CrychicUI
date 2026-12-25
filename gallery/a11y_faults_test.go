package gallery

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// a11yDialog opens a dialog whose button may carry a tooltip.
func a11yDialog(tip string) func(func(string)) {
	return func(func(string)) {
		open := ui.NewSignal(false)
		ui.Button("Open").OnClick(func() { open.Set(true) })
		ui.Dialog(open, func(ui.Element) {
			close := ui.Button("Close").OnClick(func() { open.Set(false) })
			if tip != "" {
				close.Tooltip(tip)
			}
		})
	}
}

func a11yTreeDemo(func(string)) {
	kids := func(n string) []string {
		if n == "src" {
			return []string{"main.go"}
		}
		return nil
	}
	ui.Tree(ui.NewSignalFunc([]string{"src"}, nil), func(n string) string { return n }, kids,
		func(n string, _ ui.TreeRow) { ui.Text(n) }).Select(ui.NewSignal("src")).
		RowLabel(func(n string) string { return n }).Label("Files").Style(s.Height(120))
}

// Each check finds its fault and passes what has none.
func TestA11yFaults(t *testing.T) {
	text := func(label string) func(func(string)) {
		return func(func(string)) { ui.TextInput(ui.NewSignal("")).Label(label) }
	}
	role := func(table bool) func(func(string)) {
		return func(func(string)) {
			box := ui.Column().Label("Ages")
			if table {
				box.Role(ui.RoleTable)
			}
			box.Children(func() {
				ui.Row().Role(ui.RoleRow).Children(func() { ui.Text("36").Role(ui.RoleCell) })
			})
		}
	}
	type check func(*testing.T, Entry, func(string, ...any))
	names := func(t *testing.T, e Entry, report func(string, ...any)) { a11yUnnamed(a11yOpen(t, e), "", report) }
	popups := func(t *testing.T, e Entry, report func(string, ...any)) {
		for _, o := range a11yPopupsOf(t, e) {
			a11yCheckPopup(t, e, o, report)
		}
	}
	trees := func(t *testing.T, e Entry, report func(string, ...any)) {
		a11yCheckTree(a11yOpen(t, e), report)
		a11yTreeKeys(a11yOpen(t, e), false, report)
	}
	tables := func(t *testing.T, e Entry, report func(string, ...any)) {
		a11yCheckTable(a11yRoleCounts(a11yOpen(t, e)), false, false, false, report)
	}
	clicked := func(log func(string)) {
		ui.Box().Style(s.Size(200, 100)).OnClick(func() { log("hit") })
	}
	pressed := func(log func(string)) { ui.Button("Hit").OnClick(func() { log("hit") }) }
	bare := func(func(string)) {
		ui.Box().Style(s.Size(200, 100)).Role(ui.RoleTree).Label("Files")
	}
	ran := 0
	for _, tc := range []struct {
		name  string
		demo  func(func(string))
		check check
		// want is in the first fault; "" wants none.
		want string
	}{
		{"unnamed field", text(""), names, "has no accessible name"},
		{"named field", text("Email"), names, ""},
		{"two escapes", a11yDialog("Shut it"), popups, "needs two Escapes"},
		{"one escape", a11yDialog(""), popups, ""},
		{"tree without items", bare, trees, "no element of role tree item"},
		{"tree", a11yTreeDemo, trees, ""},
		{"rows alone", role(false), tables, "outside any table"},
		{"table", role(true), tables, ""},
		{"click only", clicked, a11ySilent, "mouse only"},
		{"button", pressed, a11ySilent, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			var got []string
			tc.check(t, Entry{Category: "x", Name: tc.name, Demo: tc.demo}, func(format string, args ...any) {
				got = append(got, format)
			})
			said := func(f string) bool { return strings.Contains(f, tc.want) }
			if tc.want == "" && len(got) > 0 || tc.want != "" && !slices.ContainsFunc(got, said) {
				t.Errorf("faults %q, want %q", got, tc.want)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}
