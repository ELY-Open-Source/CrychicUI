package choice

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	sizeBase = s.Of(center, s.MinWidth(44), s.Height(36), s.Padding(0, 8))
	sizeLook = s.Of(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.Text),
		s.Hover(s.BorderColor(s.LightDark(edge(ui.LightTheme()), edge(ui.DarkTheme())))),
		s.Disabled(s.BorderColor(s.Palette.Border)),
		s.Checked(s.Background(s.Palette.Accent.Alpha(0.1)), s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Accent)))
)

// edge is a hovered size's border.
func edge(t *ui.Theme) s.Color { return t.Border.Mix(t.Text, 0.3) }

// SizeChoice is size boxes; unavailable ones are struck through.
func SizeChoice[V, U ui.ListValue[string]](label string, sizes V, unavailable U, selected *ui.Signal[string]) ui.Element {
	items := options("SizeChoice", sizes)
	gone := closed("SizeChoice unavailable size is unknown", items, kit.List[string](unavailable))
	free("SizeChoice needs a label and an empty or available selection", label, items, gone, selected)
	return picker(func() {
		kit.Log("SizeChoice", "selected", "index", place(items(), same, selected.Peek()))
	}, func(heard func(ui.Element) ui.Element) {
		ui.For(items, same, func(size string) {
			out, r := func() bool { return slices.Contains(gone(), size) }, kit.Radius(1)
			b := heard(ui.RadioBase(selected, size)).Label(size).Disabled(out).BaseStyle(sizeBase).Style(sizeLook, s.Radius(r))
			b.DrawOver(func(p *ui.Painter, box ui.Rect) {
				if !ui.Untrack(out) {
					return
				}
				kit.Inside(ui.Untrack(r), func(p *ui.Painter, r ui.Rect) {
					var strike ui.Path
					p.StrokePath(strike.MoveTo(r.X, r.Y+r.H).LineTo(r.X+r.W, r.Y), 1, s.Palette.Border)
				})(p, box)
			})
			kit.Press(b).Children(func() { ui.Text(size).Style(bold) })
		})
	}).Label(label).BaseStyle(wrapped)
}

// closed is the part of items that read names.
func closed(unknown string, items, read func() []string) func() []string {
	if read == nil {
		panic("choice: " + unknown)
	}
	needs(func() bool {
		all := items()
		return !slices.ContainsFunc(read(), func(it string) bool { return !slices.Contains(all, it) })
	}, unknown)
	return read
}

// free panics unless selected is empty or an open item.
func free(text, label string, items, gone func() []string, selected *ui.Signal[string]) {
	if label == "" || selected == nil {
		panic("choice: " + text)
	}
	needs(func() bool {
		now := selected.Get()
		return now == "" || slices.Contains(items(), now) && !slices.Contains(gone(), now)
	}, text)
}
