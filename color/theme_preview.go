package color

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	previewBar  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Height(24), s.Padding(0, 8))
	previewSide = s.Of(s.Width(64), s.Gap(8), s.Padding(8))
	previewBtn  = s.Of(s.Align(s.Center), s.Justify(s.Center), s.Size(64, 20))
	smooth      = ui.Animate(&ui.Transition{Animation: ui.Smooth, Colors: true})
)

// ThemePreview draws a small window in th; colors animate.
func ThemePreview[T ui.ThemeValue](label string, th T) ui.Element {
	const need = "color: ThemePreview needs a label and a theme"
	if label == "" || kit.IsNil(th) {
		panic(need)
	}
	var read func() *ui.Theme
	switch x := any(th).(type) {
	case *ui.Theme:
		read = func() *ui.Theme { return x }
	case func() *ui.Theme:
		read = x
	case ui.Reader[*ui.Theme]:
		read = x.Get
	}
	look := func() *ui.Theme {
		t := read()
		if t == nil {
			panic(need)
		}
		return t
	}
	shade := func(pick func(t *ui.Theme) s.Color) func() s.Color {
		return func() s.Color {
			t := look()
			return t.Resolve(pick(t))
		}
	}
	tint := func(e ui.Element, pick func(t *ui.Theme) s.Color) ui.Element {
		return e.Style(s.Background(shade(pick)), smooth)
	}
	bar := func(w float32, pick func(t *ui.Theme) s.Color) {
		tint(ui.Box().BaseStyle(s.Size(w, 6)).Style(s.Radius(999)), pick)
	}
	background := func(t *ui.Theme) s.Color { return t.Background }
	surface := func(t *ui.Theme) s.Color { return t.Surface }
	muted := func(t *ui.Theme) s.Color { return t.TextMuted }
	accent := func(t *ui.Theme) s.Color { return t.Accent }
	root := ui.Column().BaseStyle(s.Size(256, 160)).Style(s.Radius(kit.Radius(1)), s.Overflow(s.Clip), s.BorderWidth(1),
		s.BorderColor(shade(func(t *ui.Theme) s.Color { return t.Border }))).Role(ui.RoleImage).Label(label)
	return tint(root, background).Children(func() {
		tint(ui.Box().BaseStyle(previewBar).Style(s.Width(s.Fill)), surface).Children(func() {
			for _, dot := range []func(t *ui.Theme) s.Color{
				func(t *ui.Theme) s.Color { return t.Danger },
				func(t *ui.Theme) s.Color { return t.Warning },
				func(t *ui.Theme) s.Color { return t.Success },
			} {
				tint(ui.Box().BaseStyle(s.Size(8, 8)).Style(s.Radius(999)), dot)
			}
		})
		ui.Box().Style(row, s.Width(s.Fill), s.Grow(1)).Children(func() {
			tint(ui.Column().BaseStyle(previewSide).Style(s.Height(s.Fill)), surface).Children(func() {
				bar(40, muted)
				bar(32, muted)
				bar(36, accent)
			})
			ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(s.Grow(1)).Children(func() {
				bar(96, func(t *ui.Theme) s.Color { return t.Text })
				bar(144, muted)
				bar(120, muted)
				button := ui.Box().BaseStyle(previewBtn).Style(s.Radius(func() float32 { return look().Radius }))
				tint(button, accent).Children(func() { bar(32, func(t *ui.Theme) s.Color { return t.AccentText }) })
			})
		})
	})
}
