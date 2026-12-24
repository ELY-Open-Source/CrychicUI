package input

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SearchInputOptions tune a SearchInput.
type SearchInputOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// SearchInput has a search icon, clear button and Escape clearing.
func SearchInput(value *ui.Signal[string], o SearchInputOptions) ui.Element {
	if value == nil {
		panic("input: SearchInput needs a value")
	}
	def(&o.Placeholder, "Search")
	root := frame().BaseStyle(across, s.Gap(8), s.Padding(0, 8))
	return root.Children(func() {
		glyph(icon.Must("search")).Style(s.TextColor(s.Palette.TextMuted))
		in := bare(value, o.Placeholder, s.Padding(8, 0))
		in.Label(o.Placeholder)
		in.OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEscape || k.Text() == "" {
				return false
			}
			k.SetText("")
			root.SetChanged()
			sound.Play(sound.Close)
			kit.Log("SearchInput", "cleared")
			return true
		})
		forward(root, in.Element)
		clearButton("Clear search", value, 4, func() {
			root.SetChanged()
			kit.Log("SearchInput", "cleared")
		})
	})
}

// clearButton empties value; it pops in while there is text.
func clearButton(label string, value *ui.Signal[string], pad float32, cleared func()) {
	ui.Show(func() bool { return value.Get() != "" }, func() {
		b := iconButton(label, icon.Must("x"), pad, sound.Close, func() {
			value.Set("")
			cleared()
		})
		kit.Arrive(b, kit.From{Scale: 0.5, Fade: 1}, 0)
	})
}
