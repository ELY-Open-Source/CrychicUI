package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ClampOptions tune a Clamp.
type ClampOptions struct {
	// More and Less label the toggle, read once.
	More, Less string
}

var (
	springy    = s.Of(filled, ui.Animate(&ui.Transition{Animation: ui.Snappy, Size: true}))
	toggleBase = s.Of(button, s.Padding(4, 0))
)

// Clamp limits text lines and springs when toggled.
func Clamp[V ui.StringValue](text V, lines int, open *ui.Signal[bool], o ClampOptions) ui.Element {
	need("Clamp", "", "text", text)
	if lines <= 0 || open == nil {
		panic("typography: Clamp needs lines and open")
	}
	if o.More == "" {
		o.More = "More"
	}
	if o.Less == "" {
		o.Less = "Less"
	}
	root := ui.Column().BaseStyle(s.Gap(8)).Style(springy)
	return root.Children(func() {
		clamped(text, lines, open)
		toggle := kit.Press(ui.ButtonBase().BaseStyle(toggleBase).Style(hugged, accent))
		kit.OnClick(toggle, sound.Toggle, func() {
			open.Set(!open.Peek())
			root.SetChanged()
			kit.Log("Clamp", "toggled", "open", open.Peek())
		}).Children(func() {
			crossFade(ui.Text(func() string {
				if open.Get() {
					return o.Less
				}
				return o.More
			}))
		})
	})
}

// clamped is text cut to lines until open.
func clamped[V ui.StringValue](text V, lines int, open *ui.Signal[bool]) {
	ui.Text(text).Style(filled, s.MaxLines(func() int {
		if open.Get() {
			return 0
		}
		return lines
	}))
}
