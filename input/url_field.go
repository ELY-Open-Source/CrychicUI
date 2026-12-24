package input

import (
	"net/url"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// URLFieldOptions tune a URLField.
type URLFieldOptions struct {
	// Scheme, Placeholder and Error are caller copy.
	Scheme, Placeholder, Error string
}

// URLField keeps a scheme and validates hosts on blur.
func URLField(label string, value *ui.Signal[string], o URLFieldOptions) ui.Element {
	if value == nil {
		panic("input: URLField needs a value")
	}
	def(&o.Scheme, "https://")
	def(&o.Error, "Enter a valid URL host.")
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		var in *ui.TextInputElement
		frame().Children(func() {
			kit.Muted(o.Scheme).BaseStyle(s.Padding(8, 0, 8, 12))
			in = bare(value, o.Placeholder, prefixed)
			in.LabelledBy(name)
			forward(root, in.Element)
		})
		problem(leftBad(in.Element, value, func(host string) bool {
			u, err := url.Parse(o.Scheme + host)
			return err == nil && u.Hostname() != ""
		}).Get, o.Error)
	})
}
