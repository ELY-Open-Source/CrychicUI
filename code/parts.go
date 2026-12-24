package code

import (
	"fmt"
	"path"
	"reflect"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	roundBase  = s.Of(middle, s.Size(32, s.Px(32)))
	smallRound = s.Of(middle, s.Size(28, s.Px(28)))
	trackBase  = s.Of(across, fixed, s.Padding(2))
	sideBase   = s.Of(middle, s.Width(88), s.Padding(4, 8))
	sideFace   = s.Of(across, s.Gap(6))
	actionBase = s.Of(middle, s.Padding(6, 12))
	headBase   = s.Of(across, s.Gap(8), s.Padding(4, 4, 4, 12))
	chipBase   = s.Of(across, fixed, s.Gap(6))
	lightsBase = s.Of(across, s.Gap(6), s.Padding(8, 12))
	captionGap = s.Of(down, s.Gap(4))

	hot      = s.Background(s.Palette.SurfaceHover)
	inverse  = s.Of(s.Background(s.Palette.Inverse), s.TextColor(s.Palette.InverseText))
	primary  = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Hover(s.Background(s.Palette.AccentHover)))
	fgFaint  = s.BorderColor(s.Palette.InverseText.Alpha(0.12))
	termCard = s.Of(fill, clip, inverse, s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.06)}))
	surface  = s.Of(fill, clip, s.Background(s.Palette.Surface), framed)
	cross    = ui.ContentTransition{}

	iconChevron     = icon.Must("chevron-right")
	iconSpin        = icon.Must("rotate-cw")
	iconCheckCircle = icon.Must("circle-check")
	iconXCircle     = icon.Must("circle-x")
	iconPackage     = icon.Must("package")
	iconCommit      = icon.Must("git-commit-horizontal")
)

// always is a text that never changes.
func always(text string) func() string { return func() string { return text } }

// words reads any text value.
func words[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	return always(reflect.ValueOf(v).String())
}

func svg(glyph string) *ui.SVG { return icon.Must(glyph) }

// round is an icon button; the caller plays its cue.
func round(name, glyph func() string, base s.Attr, onClick func()) ui.Element {
	return kit.Press(ui.ButtonBase().Label(name).Tooltip(name)).BaseStyle(base).Style(pill, s.Hover(hot)).OnClick(onClick).Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must(glyph()) }).Style(square(16)).ContentTransition(cross)
	})
}

// pair is a two-way switch; pick hears each click.
func pair(left, right, leftGlyph, rightGlyph string, onLeft func() bool, pick func(left bool)) {
	at := ui.AnimateTo(func() float32 { return unit(!onLeft()) }, ui.Snappy)
	inset := kit.Space(0.5)
	track := ui.Row().BaseStyle(trackBase).Style(pill, s.Background(s.Palette.Surface), framed).FocusGroup(ui.Horizontal)
	track.Draw(kit.Inside(999, func(p *ui.Painter, b ui.Rect) {
		pad := ui.Untrack(inset) + 1
		w := (b.W - 2*pad) / 2
		p.Fill(ui.Rect{X: b.X + pad + w*at.Peek(), Y: b.Y + pad, W: w, H: b.H - 2*pad}, s.Palette.Background, 999)
	}))
	ui.Effect(func() {
		at.Get()
		inset()
		track.Repaint()
	})
	track.Children(func() {
		pairSide(left, leftGlyph, onLeft, func() { pick(true) })
		pairSide(right, rightGlyph, func() bool { return !onLeft() }, func() { pick(false) })
	})
}

func pairSide(name, glyph string, on func() bool, onClick func()) {
	kit.Press(ui.ButtonBase().Label(name).Checked(on)).BaseStyle(sideBase).
		Style(pill, muted, s.Hover(s.TextColor(s.Palette.Text)), s.When(on, s.TextColor(s.Palette.Text))).OnClick(onClick).Children(func() {
		ui.Row().BaseStyle(sideFace).Children(func() {
			ui.Icon(icon.Must(glyph)).Style(square(14))
			ui.Text(name).Style(fixed, font(0.8))
		})
	})
}

// action is a labeled icon button; callers play its cue.
func action(label, glyph string, look s.Attr, onClick func()) ui.Element {
	return kit.Press(ui.ButtonBase().Label(label)).BaseStyle(actionBase).Style(rounded(), look).OnClick(onClick).Children(func() {
		ui.Row().BaseStyle(sideFace).Children(func() {
			ui.Icon(icon.Must(glyph)).Style(square(14))
			ui.Text(label).Style(fixed, bold, font(0.85))
		})
	})
}

// quiet is the look of a secondary action.
var quiet = s.Of(s.Background(s.Palette.Background), framed, s.Hover(hot))

// captioned shows a caption over its field.
func captioned[V ui.StringValue](caption V, field func()) {
	ui.Column().BaseStyle(captionGap).Style(fill, s.MinWidth(0)).Children(func() {
		fieldLabel(caption)
		field()
	})
}

// fieldLabel is the visible caption over an input.
func fieldLabel[V ui.StringValue](text V) ui.Element { return kit.Muted(text).Style(bold, font(0.75)) }

// codeHeader is a file bar: glyph, title, language and actions.
func codeHeader(title, lang string, actions func()) {
	ui.Row().BaseStyle(headBase).Style(fill, hot, under).Children(func() {
		ui.Icon(icon.Must(glyphFor(title))).Style(square(16), muted)
		ui.Text(title).Style(mono, bold, grows, single, font(0.8))
		if lang != "" && lang != title {
			langChip(always(lang))
		}
		if actions != nil {
			actions()
		}
	})
}

// langChip is a language name after its colored dot.
func langChip(lang func() string) {
	ui.Row().BaseStyle(chipBase).Children(func() {
		ui.Box().BaseStyle(square(8)).Style(pill, s.Background(func() s.Color {
			ink, _ := langInk(lang())
			return ink
		}))
		kit.Muted(lang).Style(fixed, font(0.75))
	})
}

// langInk is a language's theme color; known reports a match.
func langInk(lang string) (ink s.Color, known bool) {
	switch strings.ToLower(lang) {
	case "go":
		return s.Palette.Accent, true
	case "js", "javascript", "ts", "typescript", "json":
		return s.Palette.Warning, true
	case "py", "python", "sh", "bash", "shell":
		return s.Palette.Success, true
	case "rs", "rust", "html", "css":
		return s.Palette.Danger, true
	}
	return s.Palette.TextMuted, false
}

// glyphFor picks a Lucide file icon by extension.
func glyphFor(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".go", ".js", ".ts", ".py", ".rs", ".json", ".html", ".css", ".c", ".java":
		return "file-code"
	case ".sh", ".bash", ".zsh":
		return "file-terminal"
	case ".md", ".txt":
		return "file-text"
	case "":
		return "code"
	}
	return "file"
}

// termChrome is a terminal title bar with three lights.
func termChrome(title string) {
	ui.Row().BaseStyle(lightsBase).Style(fill, s.BorderWidth(0, 0, 1, 0), fgFaint).Children(func() {
		for _, ink := range []s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.Success} {
			ui.Box().BaseStyle(square(10)).Style(pill, s.Background(ink))
		}
		ui.Text(title).Style(grows, single, s.TextAlign(s.Center), s.TextColor(s.Palette.InverseText.Alpha(0.6)), font(0.75))
		ui.Box().BaseStyle(s.Of(s.Width(38), fixed))
	})
}

// valueInk colors a debugger value by its look.
func valueInk(v string) s.Color {
	switch {
	case strings.HasPrefix(v, `"`), strings.HasPrefix(v, "'"):
		return s.Palette.Success
	case v == "true", v == "false", v == "nil", v == "null":
		return s.Palette.Warning
	case v != "" && (v[0] == '-' || v[0] >= '0' && v[0] <= '9'):
		return s.Palette.Accent
	}
	return s.Palette.Text
}

// StackFrame is one frame of a trace or stack.
type StackFrame struct {
	ID         string
	Func, File string
	Line       int
	App        bool
}

func frameID(f StackFrame) string { return f.ID }

// frames panics on a frame missing data.
func frames(component string, list []StackFrame) {
	for _, f := range list {
		if f.Func == "" || f.File == "" || f.Line < 0 {
			panic(fmt.Sprintf("code: %s frames need a function, a file and a line", component))
		}
	}
}

// kindBadge is the icon tile of a symbol kind.
func kindBadge(kind SymbolKind) {
	glyphs := [4]string{"square-function", "box", "variable", "pi"}
	inks := [4]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.TextMuted}
	ui.Box().BaseStyle(s.Of(middle, square(22))).Style(rounded(), s.Background(inks[kind].Alpha(0.14)), s.TextColor(inks[kind])).
		Children(func() { ui.Icon(icon.Must(glyphs[kind])).Style(square(14)) })
}
