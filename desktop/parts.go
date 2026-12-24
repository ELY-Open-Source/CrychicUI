package desktop

import (
	"reflect"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	middle   = s.Of(across, s.Justify(s.Center))
	centered = s.Align(s.Center)
	filled   = s.Width(s.Fill)
	kept     = s.NoShrink(true)
	rest     = s.Of(s.Grow(1), s.MinWidth(0))
	single   = s.Of(s.MinWidth(0), s.SingleLine(true))
	restLine = s.Of(rest, s.SingleLine(true))
	fullLine = s.Of(filled, single)
	hugging  = s.Of(kept, s.SingleLine(true))
	bold     = s.FontWeight(s.Bold)
	center   = s.TextAlign(s.Center)
	mono     = s.Font("monospace")
	pill     = s.Radius(999)
	muted    = s.TextColor(s.Palette.TextMuted)
	halves   = s.Of(s.Columns(s.Repeat(2, s.Fr(1))))
	eased    = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	fades    = ui.ContentTransition{}

	edged    = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	under    = s.Of(s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	bar      = s.Background(s.Palette.SurfaceHover)
	paper    = s.Background(s.Palette.Background)
	faint    = s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.06)})
	raised   = s.Of(bar, edged, floating(0.12))
	windowed = s.Of(filled, s.Overflow(s.Clip), edged, paper, floating(0.16))
	cardLook = s.Of(filled, edged, paper, faint)

	// checks fills a picked item with a faint accent.
	checks = s.Checked(s.Background(s.Palette.Accent.Alpha(0.12)))
	// accented is the main action, lighting on hover.
	accented = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Hover(s.Background(s.Palette.AccentHover)))
	// framed lights its border while its input has focus.
	framed = s.Of(s.BorderWidth(1), s.FocusWithin(s.BorderColor(s.Palette.Accent)), eased)
)

func floating(a float32) s.Attr {
	return s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: kit.Shade(a)})
}

// lights up to ink under the pointer.
func hovers(ink s.Color, a float32) s.Attr {
	return s.Of(s.Background(ink.Alpha(0)), s.Hover(s.Background(ink.Alpha(a))))
}

// surfaces goes from one fill to another on hover.
func surfaces(from, to s.Color) s.Attr {
	return s.Of(s.Background(from), s.Hover(s.Background(to)))
}

// rem is a font size of n root sizes.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// rounded corners follow n times the theme's radius.
func rounded(n float32) s.Attr { return s.Radius(kit.Radius(n)) }

// size is n units wide and h units high.
func size(w, h float32) s.Attr { return s.Of(s.Width(w*4), s.Height(h*4)) }

// blend follows a color k of the way between two.
func blend(from, to s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color {
		t := c.Theme()
		return t.Resolve(from).Mix(t.Resolve(to), k)
	}
}

// hoverBlend hovers to a color between two, k along.
func hoverBlend(from, to s.Color, k float32) s.Attr {
	mixed := blend(from, to, k)
	return s.Dynamic(func() s.Attr { return s.Hover(s.Background(mixed())) })
}

// glyph is a Lucide icon size DIP square.
func glyph[V ui.StringValue](name V, dip float32) ui.Element {
	var el ui.Element
	if read, ok := any(name).(func() string); ok {
		el = ui.Icon(func() *ui.SVG { return icon.Must(read()) }).ContentTransition(fades)
	} else {
		el = ui.Icon(icon.Must(reflect.ValueOf(name).String()))
	}
	return el.Style(s.Width(dip), s.Height(dip), kept)
}

// card is the shared arriving card surface.
func card(base ...s.Attr) ui.Element {
	return kit.Arrive(ui.Column().BaseStyle(base...).Style(cardLook, rounded(1.5)), kit.From{Y: 8, Fade: 1}, 0)
}

// window is a floating window surface that settles in.
func window(base ...s.Attr) ui.Element {
	return kit.Arrive(ui.Column().BaseStyle(base...).Style(windowed, rounded(2)), kit.From{Scale: 0.97, Fade: 1}, 0)
}

var (
	titleBase  = s.Of(across, s.Gap(12), s.Padding(10, 12))
	lightsBase = s.Of(across, s.Gap(6), s.Width(52))
)

// titleBar is a window bar: lights and a title.
func titleBar(title func() string, active func() bool) {
	ui.Box().BaseStyle(titleBase).Style(filled, bar, under).Children(func() {
		lights(active)
		ui.Text(title).Style(rem(0.8), bold, muted, center, restLine, s.When(active, s.TextColor(s.Palette.Text)))
		// As wide as the lights, it keeps the title centered.
		ui.Box().BaseStyle(s.Width(52)).Style(kept)
	})
}

// lights are a window's three dots, grey when inactive.
func lights(active func() bool) {
	ui.Box().BaseStyle(lightsBase).Style(kept).Children(func() {
		for _, ink := range [3]s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.Success} {
			ui.Box().BaseStyle(size(3, 3)).Style(pill, s.Background(s.Palette.Border), s.When(active, s.Background(ink)))
		}
	})
}

// tile is a tinted icon square, n units wide.
func tile[V ui.StringValue](mark V, ink s.Color, n float32) ui.Element {
	box := ui.Box().BaseStyle(middle, size(n, n)).Style(kept, rounded(1), s.Background(ink.Alpha(0.12)), s.TextColor(ink))
	return box.Children(func() {
		glyph(mark, 0).Style(s.Width(kit.Space(n/2)), s.Height(kit.Space(n/2)))
	})
}

// avatar is a photo or initials circle, n units wide.
func avatar(name string, photo func() *ui.Bitmap, n float32) {
	display.Avatar(name, photo).Style(s.Width(kit.Space(n)), s.Height(kit.Space(n)), rem(n*0.08), kept, s.AlignSelf(s.Center))
}

// empty is what a list without items shows.
func empty(mark, text string) {
	ui.Column().BaseStyle(s.Gap(8), centered, s.Padding(32, 0)).Style(filled).Children(func() {
		kit.Arrive(glyph(mark, 24).Style(muted), kit.From{Scale: 0.7, Fade: 1}, 0)
		kit.Muted(text).Style(rem(0.84), filled, center)
	})
}

// search is an input whose edits report on root.
func search(root ui.Element, component, label string, query *ui.Signal[string], n float32) {
	ui.TextInputBase(query).Placeholder(label).OnChange(func() {
		root.SetChanged()
		kit.Log(component, "query", "runes", utf8.RuneCountInString(query.Peek()))
	}).Label(label).Style(rem(n), rest)
}

var (
	panelBase = s.Of(s.Gap(2), s.Padding(4))
	itemBase  = s.Of(across, s.Padding(6, 8))
	// itemLook lights under the pointer and the keys.
	itemLook = s.Of(filled, eased, s.Background(s.Palette.Accent.Alpha(0)), s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
		s.Focused(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
	triggerLook = hovers(s.Palette.Border, 0.6)
	triggerOpen = s.Background(s.Palette.Border.Alpha(0.6))
)

// menu is a menu button's parts; opening reports on root.
func menu(root ui.Element, component string) (*ui.MenuParts, *ui.Signal[bool]) {
	open := ui.NewSignal(false)
	ui.Watch(open.Get, func(on, _ bool) {
		if on {
			root.SetChanged()
			sound.Play(sound.Open)
			kit.Log(component, "opened")
		}
	})
	return ui.MenuBase(open), open
}

// menuPanel is a menu's popup, width DIP wide or more.
func menuPanel(m *ui.MenuParts, width float32, head, items func()) {
	m.Popup(func(panel ui.Element) {
		panel.BaseStyle(panelBase, s.MinWidth(width)).Style(paper, edged, floating(0.16), rounded(1), s.Origin(0, 0))
		kit.Arrive(panel, kit.From{Scale: 0.95, Fade: 1}, 0)
		head()
		ui.Column().BaseStyle(s.Gap(2), s.MaxHeight(288)).Style(filled, s.Overflow(s.Scroll)).Children(items)
	})
}

// menuRow is a command: icon, label and shortcut.
func menuRow(m *ui.MenuParts, base s.Attr, mark, label, shortcut func() string, choose func()) {
	m.Item().BaseStyle(itemBase, base).Style(itemLook, rounded(1)).Label(label).OnClick(choose).Children(func() {
		ui.Show(func() bool { return mark() != "" }, func() { glyph(mark, 14) })
		ui.Text(label).Style(rem(0.8), restLine)
		ui.Text(shortcut).BaseStyle(s.MaxWidth(96)).Style(rem(0.74), hugging, s.Opacity(0.6)).
			Hidden(func() bool { return shortcut() == "" })
	})
}
