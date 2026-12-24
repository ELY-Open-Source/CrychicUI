package input

import (
	"regexp"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RegexFieldOptions tune a RegexField.
type RegexFieldOptions struct {
	// Label, Error and Matches are caller copy.
	Label, Error, Matches string
}

// RegexField shows a match count for a pattern and sample.
func RegexField[V ui.StringValue](pattern *ui.Signal[string], sample V, o RegexFieldOptions) ui.Element {
	if pattern == nil {
		panic("input: RegexField needs a pattern")
	}
	if kit.IsNil(sample) {
		panic("input: RegexField requires non-nil sample")
	}
	def(&o.Label, "Pattern")
	def(&o.Error, "Enter a valid regular expression.")
	def(&o.Matches, "matches")
	read := str(sample)
	// matches is -1 for an invalid pattern.
	matches := ui.NewMemo(func() int {
		re, err := regexp.Compile(pattern.Get())
		if err != nil {
			return -1
		}
		return len(re.FindAllStringIndex(read(), -1))
	})
	root := stack(4)
	return root.Children(func() {
		name := caption(o.Label)
		in := themed(pattern, o.Label)
		in.LabelledBy(name)
		forward(root, in.Element)
		problem(func() bool { return matches.Get() < 0 }, o.Error)
		ui.Show(func() bool { return matches.Get() >= 0 }, func() {
			kit.Muted(func() string { return strconv.Itoa(max(0, matches.Get())) + " " + o.Matches }).
				Style(s.FontSize(kit.Rem(0.85))).ContentTransition(ui.ContentTransition{})
		})
	})
}
