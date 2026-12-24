package color

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContrastOptions tune a Contrast.
type ContrastOptions struct {
	// Sample is shown text; AA and AAA name marks.
	Sample, AA, AAA string
	// Pass and Fail tell assistive technology each result.
	Pass, Fail string
}

var (
	cardBase = s.Of(row, s.Justify(s.Center), s.Size(80, 56))
	cardLook = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border), snappy)
	markBase = s.Of(row, s.Gap(4), s.Padding(2, 8))
	markLook = s.Of(s.Radius(999), s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Danger), snappy)
)

// Contrast shows fg on bg, its ratio and marks.
func Contrast[F, B s.ColorValue](fg F, bg B, o ContrastOptions) ui.Element {
	ink, back := follow(fg), follow(bg)
	if ink == nil || back == nil {
		panic("color: Contrast requires non-nil fg or bg")
	}
	def(&o.Sample, "Aa")
	def(&o.AA, "AA")
	def(&o.AAA, "AAA")
	def(&o.Pass, "passes")
	def(&o.Fail, "fails")
	r := func() float64 { return ratio(ink.Get().Over(back.Get()), back.Get()) }
	return ui.Row().BaseStyle(row, s.Gap(12)).Style(start).Children(func() {
		ui.Box().BaseStyle(cardBase).Style(cardLook, s.Radius(kit.Radius(1)), s.Background(back)).Children(func() {
			ui.Text(o.Sample).Style(s.FontSize(kit.Rem(1.75)), bold, s.TextColor(ink), snappy)
		})
		ui.Column().BaseStyle(s.Gap(6)).Children(func() {
			kit.Numeric(func() string { return fmt.Sprintf("%.2f:1", r()) }).Style(s.FontSize(kit.Rem(1.25)), bold)
			ui.Row().BaseStyle(row, s.Gap(8)).Children(func() {
				mark(o.AA, func() bool { return r() >= 4.5 }, o)
				mark(o.AAA, func() bool { return r() >= 7 }, o)
			})
		})
	})
}

// mark is a pass or fail pill.
func mark(name string, pass func() bool, o ContrastOptions) {
	pick := func(yes, no string) string {
		if pass() {
			return yes
		}
		return no
	}
	pill := ui.Row().BaseStyle(markBase).Style(markLook, s.When(pass, s.Background(s.Palette.Success))).
		Role(ui.RoleText).Label(func() string { return name + " " + pick(o.Pass, o.Fail) })
	pill.Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must(pick("check", "x")) }).Style(s.Size(16, 16)).
			ContentTransition(ui.ContentTransition{})
		ui.Text(name).Style(s.FontSize(kit.Rem(0.85)), bold)
	})
}
