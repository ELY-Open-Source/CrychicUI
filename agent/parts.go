package agent

import (
	"fmt"
	"reflect"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	centered = s.Of(s.Align(s.Center), s.Justify(s.Center))
	filled   = s.Width(s.Fill)
	kept     = s.NoShrink(true)
	flexible = s.Of(s.Grow(1), s.MinWidth(0))
	hugged   = s.AlignSelf(s.Start)
	oneLine  = s.SingleLine(true)
	restLine = s.Of(flexible, oneLine)
	bold     = s.FontWeight(s.Bold)
	mono     = s.Font("monospace")
	pill     = s.Radius(999)
	muted    = s.TextColor(s.Palette.TextMuted)
	accent   = s.TextColor(s.Palette.Accent)
	onAccent = s.TextColor(s.Palette.AccentText)
	tinted   = s.Background(s.Palette.Accent.Alpha(0.12))
	bordered = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	panel    = s.Of(filled, bordered, s.Background(s.Palette.Background))
	snappy   = ui.Animate(&ui.Transition{Animation: ui.Snappy})

	hovering = s.Hover(s.Background(s.Palette.SurfaceHover))
	// chosen marks a list's choice, hovered or not.
	chosen = s.Of(hovering, s.Checked(s.Background(s.Palette.Accent.Alpha(0.1))))
	solid  = s.Of(s.Background(s.Palette.Accent), onAccent, s.Hover(s.Background(s.Palette.AccentHover)))
	ringed = s.Of(bordered, s.FocusWithin(s.BorderColor(s.Palette.Accent)), snappy)
	quiet  = s.Of(bordered, s.Background(s.Palette.Background), hovering)

	countBase = s.Of(s.Padding(0, 6))
	countLook = s.Of(kept, pill, bold, accent, tinted)
	roundBase = s.Of(across, s.Justify(s.Center), s.Size(32))
)

// rem is a font size of n root sizes.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// rounded has the theme's corner radius.
func rounded() s.Attr { return s.Radius(kit.Radius(1)) }

// blend follows the theme's mix of two palette colors.
func blend(from, to s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color {
		t := c.Theme()
		return t.Resolve(from).Mix(t.Resolve(to), k)
	}
}

// glyph is a Lucide icon 16 DIP square.
func glyph[V ui.StringValue](name V) ui.Element {
	var el ui.Element
	if read, ok := any(name).(func() string); ok {
		el = ui.Icon(func() *ui.SVG { return icon.Must(read()) })
	} else {
		el = ui.Icon(icon.Must(reflect.ValueOf(name).String()))
	}
	return el.Style(s.Size(16), kept)
}

// StepState is the state of a step or tool call.
type StepState uint8

// Step states.
const (
	StepPending StepState = iota
	StepRunning
	StepDone
	StepFailed
)

// Source is a web page an answer cites.
type Source struct {
	Title, Host, URL, Snippet string
}

func validSource(component string, src Source) {
	if src.Title == "" || src.Host == "" || src.URL == "" {
		panic(fmt.Sprintf("agent: %s source needs a title, a host and a URL", component))
	}
}

// opener opens src's page if its scheme is safe.
func opener(src Source) func() {
	c := ui.Current()
	return func() {
		if ui.SafeToOpen(src.URL) {
			c.OpenURL(src.URL)
		}
	}
}

// mark draws a state: dashed, spinning, checked or crossed.
func mark(state func() StepState) {
	popping := kit.From{Scale: 0.4, Fade: 1}
	ui.Box().BaseStyle(centered, s.Size(20)).Style(kept).Children(func() {
		ui.DynamicOn(state, func(now StepState) {
			switch now {
			case StepRunning:
				turn := ui.Keyframes([]ui.Keyframe{{}, {At: time.Second, Value: 360}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
				glyph("loader-circle").Style(accent, ui.LivePose(ui.AnimatedPose{Rotate: turn}))
			case StepDone:
				kit.Arrive(glyph("circle-check").Style(s.TextColor(s.Palette.Success)), popping, 0)
			case StepFailed:
				kit.Arrive(glyph("circle-x").Style(s.TextColor(s.Palette.Danger)), popping, 0)
			default:
				glyph("circle-dashed").Style(muted)
			}
		})
	})
}

// tile is a tinted square, units wide, with an icon.
func tile[V ui.StringValue](name V, ink func() s.Color, units float32) {
	ui.Box().BaseStyle(centered, s.Size(4*units)).Style(kept, rounded(), s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(0.12) })).Children(func() { glyph(name) })
}

// hostTile is a site's first letter in a tinted square.
func hostTile(host string) {
	r, _ := utf8.DecodeRuneInString(host)
	ui.Box().BaseStyle(centered, s.Size(20)).Style(kept, s.Radius(kit.Space(1)), s.Background(s.Palette.Accent.Alpha(0.14))).
		Children(func() { ui.Text(string(unicode.ToUpper(r))).Style(rem(0.7), bold, accent) })
}

// meterInk turns accent, warning, then danger as share fills.
func meterInk(share func() float64) func() s.Color {
	return func() s.Color {
		switch at := share(); {
		case at >= 0.95:
			return s.Palette.Danger
		case at >= 0.8:
			return s.Palette.Warning
		}
		return s.Palette.Accent
	}
}

// bar is a thin track filled to share in ink.
func bar(share func() float64, ink func() s.Color) {
	track := ui.Box().BaseStyle(s.Height(6)).Style(filled, pill, s.Background(s.Palette.SurfaceHover))
	w := ui.AnimateTo(func() float32 { return float32(min(max(share(), 0), 1)) }, ui.Smooth)
	repaint(track, func() {
		w.Get()
		ink()
	})
	track.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		if at := w.Peek(); at > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*at), H: r.H}, ui.Untrack(ink), 999)
		}
	}))
}

// round is an icon button; the caller sets its click.
func round[V ui.StringValue](name string, mark V) ui.Element {
	b := kit.Press(ui.ButtonBase().BaseStyle(roundBase).Style(kept, pill, hovering).Label(name).Tooltip(name))
	return b.Children(func() { glyph(mark).ContentTransition(ui.ContentTransition{}) })
}

// tag is a small muted pill of text.
func tag[V ui.StringValue](text V) ui.Element {
	return kit.Muted(text).BaseStyle(s.Padding(2, 6)).Style(muted, rem(0.75), pill, s.Background(s.Palette.Surface))
}

// note is muted text, n root sizes high.
func note[V ui.StringValue](text V, n float32) ui.Element { return kit.Muted(text).Style(rem(n)) }

// textButton shows its label in padding y, x.
func textButton(label string, y, x float32, look, words s.Attr) ui.Element {
	b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Justify(s.Center), s.NoShrink(true), s.Padding(y, x)).
		Style(look, rounded()).Label(label))
	return b.Children(func() { ui.Text(label).Style(words, kept) })
}

// Decision is an Approval's outcome.
type Decision uint8

// Decisions.
const (
	Undecided Decision = iota
	Allowed
	Denied
)

// verdict names a decision, or shows the buttons before one.
func verdict(decision *ui.Signal[Decision], yes, no string, buttons func()) {
	ui.DynamicOn(decision.Get, func(now Decision) {
		if now == Undecided {
			buttons()
			return
		}
		text, name, ink := yes, "circle-check", s.Palette.Success
		if now == Denied {
			text, name, ink = no, "circle-x", s.Palette.Danger
		}
		done := ui.Row().BaseStyle(across, s.Gap(6)).Style(s.TextColor(ink))
		kit.Arrive(done, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
			glyph(name)
			ui.Text(text).Style(bold)
		})
	})
}

// known checks a decision wherever it changes.
func known(decision *ui.Signal[Decision], bad string) {
	ui.Effect(func() {
		if decision.Get() > Denied {
			panic(bad)
		}
	})
}

// starter is a prompt chip; its text stays inside.
func starter(item func() Suggestion, on func() bool) ui.Element {
	text := func() string { return item().Text }
	b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Justify(s.Center), s.Gap(6), s.Padding(6, 12)).
		Style(pill, s.MaxWidth(s.Percent(100)), bordered, s.Background(s.Palette.Background), s.Hover(s.BorderColor(s.Palette.Accent)),
			s.Checked(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.08)))).
		Label(text).Checked(on))
	return kit.Lift(b).Children(func() {
		glyph(func() string { return item().Icon }).Style(accent)
		ui.Text(text).BaseStyle(s.MaxWidth(176)).Style(rem(0.9), kept)
	})
}

// stateBadge is a colored pill naming state.
func stateBadge(state func() StepState, pending, running, done, failed string) {
	ui.DynamicOn(state, func(now StepState) {
		text, v := pending, display.BadgeNeutral
		switch now {
		case StepRunning:
			text, v = running, display.BadgeAccent
		case StepDone:
			text, v = done, display.BadgeSuccess
		case StepFailed:
			text, v = failed, display.BadgeDanger
		}
		display.Badge(text, display.BadgeOptions{Variant: v})
	})
}
