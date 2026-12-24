package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThemeMode is the chosen color theme.
type ThemeMode int

const (
	ThemeLight ThemeMode = iota
	ThemeDark
	ThemeSystem
)

// Density is the chosen spacing.
type Density int

const (
	DensityCompact Density = iota
	DensityComfortable
	DensitySpacious
)

// AppearanceOptions word the card.
type AppearanceOptions struct{ Title, Theme, Light, Dark, System, Density, Compact, Comfortable, Spacious string }

// Appearance picks theme and density; cue Select.
func Appearance(mode *ui.Signal[ThemeMode], density *ui.Signal[Density], o AppearanceOptions) ui.Element {
	bad := fmt.Sprintf("account: Appearance %q needs a theme and density in range", o.Title)
	if mode == nil || density == nil {
		panic(bad)
	}
	ui.Effect(func() {
		m, d := mode.Get(), density.Get()
		if m < ThemeLight || m > ThemeSystem || d < DensityCompact || d > DensitySpacious {
			panic(bad)
		}
	})
	def(&o.Title, "Appearance")
	def(&o.Theme, "Theme")
	def(&o.Light, "Light")
	def(&o.Dark, "Dark")
	def(&o.System, "System")
	def(&o.Density, "Density")
	def(&o.Compact, "Compact")
	def(&o.Comfortable, "Comfortable")
	def(&o.Spacious, "Spacious")
	root := card(formBase).Role(ui.RoleGroup)
	return root.Children(func() {
		head("palette", o.Title, "")
		kit.Muted(o.Theme).Style(size(0.78), bold)
		modes := ui.Row().BaseStyle(row, s.Gap(10)).Style(filled).Role(ui.RoleRadioGroup).Label(o.Theme)
		modes.Children(func() {
			stagger := kit.Stagger()
			for i, name := range []string{o.Light, o.Dark, o.System} {
				m := ThemeMode(i)
				on := func() bool { return mode.Get() == m }
				b := kit.Press(ui.ButtonBase().BaseStyle(s.Gap(8), s.Padding(8)).Role(ui.RoleRadio).Label(name).Checked(on).
					Style(share, rounded(1), plain, edged))
				choose(root, b, mode, m, sound.Select, func() { kit.Log("Appearance", "theme", "mode", i) })
				stagger(b).Children(func() {
					preview(m)
					ui.Row().BaseStyle(row, s.Gap(6)).Style(filled).Children(func() {
						ui.Text(name).Style(size(0.8), bold, s.Grow(1), single)
						ui.Show(on, func() {
							kit.Arrive(glyph("circle-check", 14).Style(s.TextColor(s.Palette.Accent)), kit.From{Scale: 0.4, Fade: 1}, 0)
						})
					})
				})
			}
		})
		kit.Muted(o.Density).Style(size(0.78), bold)
		densities(root, density, o)
	})
}

// densities is a segmented control with a sliding thumb.
func densities(root ui.Element, density *ui.Signal[Density], o AppearanceOptions) {
	at, inset := ui.AnimateTo(func() float32 { return float32(density.Get()) }, ui.Snappy), kit.Space(0.75)
	bar := ui.Row().BaseStyle(row, s.Padding(3)).Style(filled, rounded(1), s.Background(s.Palette.SurfaceHover)).
		Role(ui.RoleRadioGroup).Label(o.Density)
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		pad := ui.Untrack(inset)
		w := (r.W - 2*pad) / 3
		p.Fill(ui.Rect{X: r.X + pad + at.Peek()*w, Y: r.Y + pad, W: w, H: r.H - 2*pad}, s.Palette.Background, p.Theme().Radius*0.75)
	})
	repaint(bar, func() { at.Get(); inset() })
	bar.Children(func() {
		for i, name := range []string{o.Compact, o.Comfortable, o.Spacious} {
			d := Density(i)
			b := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Padding(6, 4)).Role(ui.RoleRadio).Label(name).
				Checked(func() bool { return density.Get() == d }).
				Style(share, rounded(0.75), muted, s.Hover(s.TextColor(s.Palette.Text)), s.Checked(s.TextColor(s.Palette.Text))))
			choose(root, b, density, d, sound.Select, func() { kit.Log("Appearance", "density", "value", i) })
			b.Children(func() { ui.Text(name).Style(size(0.8), bold, single) })
		}
	})
}

// preview draws a tiny window in the mode's colors.
func preview(m ThemeMode) {
	box := ui.Box().BaseStyle(s.Height(56)).Style(filled, rounded(0.75), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		paint := func(x, w float32, bg, fg s.Color) {
			p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, bg, 0)
			p.Fill(ui.Rect{X: x + t.Space(2), Y: r.Y + t.Space(2), W: w*0.5 - t.Space(2), H: t.Space(1.5)}, t.Accent, 999)
			for k := range 3 {
				y := r.Y + t.Space(5) + float32(k)*t.Space(2.5)
				p.Fill(ui.Rect{X: x + t.Space(2), Y: y, W: w*(0.75-0.15*float32(k)) - t.Space(2), H: t.Space(1)}, fg.Alpha(0.35), 999)
			}
		}
		light, dark := t.Resolve(t.Background), t.Resolve(t.Text)
		if t.Dark {
			light, dark = dark, light
		}
		p.Clip(r, t.Radius*0.75, func() {
			switch m {
			case ThemeLight:
				paint(r.X, r.W, light, dark)
			case ThemeDark:
				paint(r.X, r.W, dark, light)
			default:
				paint(r.X, r.W/2, light, dark)
				paint(r.X+r.W/2, r.W/2, dark, light)
			}
		})
	})
}
