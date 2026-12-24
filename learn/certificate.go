package learn

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Award is who completed what, when, and who signs it.
type Award struct {
	Name, Course, Issuer, Signer, ID string
	Date                             time.Time
}

// CertificateOptions word the certificate; Date is a time layout.
type CertificateOptions struct{ Title, Awarded, For, Date, Signed, Number string }

var (
	frameBase = s.Of(s.Gap(10), s.Align(s.Center), s.Padding(20, 16))
	frameLook = s.Of(filled, s.BorderWidth(1), s.BorderColor(s.Palette.Warning.Alpha(0.5)), s.Background(s.Palette.Warning.Alpha(0.04)))
	sealLook  = s.Of(s.Background(s.Palette.Warning.Alpha(0.16)), s.BorderColor(s.Palette.Warning.Alpha(0.6)), s.TextColor(s.Palette.Warning))
	signBase  = s.Of(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(16), s.Padding(12, 0, 0, 0))
)

// Certificate shows a completion certificate with a seal.
func Certificate(a Award, o CertificateOptions) ui.Element {
	if blank(a.Name) || blank(a.Course) || blank(a.Issuer) || a.Date.IsZero() {
		panic(fmt.Sprintf("learn: Certificate %q needs a name, course, issuer and date", a.Course))
	}
	def(&o.Title, "Certificate of completion")
	def(&o.Awarded, "This certifies that")
	def(&o.For, "has completed")
	def(&o.Date, "January 2, 2006")
	def(&o.Signed, "Signed")
	def(&o.Number, "No. %s")
	small := func(text string) { kit.Muted(text).Style(rem(0.76), filled, middle) }
	return card(s.Padding(8)).Role(ui.RoleGroup).Label(o.Title).Children(func() {
		ui.Column().BaseStyle(frameBase).Style(frameLook, s.Radius(kit.Radius(1))).Children(func() {
			kit.Arrive(disc(14).Style(sealLook, s.BorderWidth(kit.Space(0.5))), kit.From{Scale: 0.4, Fade: 1}, 200*time.Millisecond).
				Children(func() { glyph("award", 28) })
			ui.Text(strings.ToUpper(o.Title)).
				Style(rem(0.72), bold, filled, middle, s.TextColor(blend(s.Palette.Warning, s.Palette.Text, 0.4)))
			small(o.Awarded)
			kit.Arrive(ui.Text(a.Name).Style(s.Font("serif"), rem(1.6), bold, filled, middle), rising, 350*time.Millisecond)
			ui.Box().BaseStyle(s.Width(96)).Style(s.Height(1), s.Background(s.Palette.Warning.Alpha(0.5)))
			small(o.For)
			ui.Text(a.Course).Style(bold, filled, middle)
			ui.Box().BaseStyle(signBase).Style(filled).Children(func() {
				signed(a.Date.Format(o.Date), a.Issuer)
				if a.Signer != "" {
					signed(a.Signer, o.Signed)
				}
			})
			if a.ID != "" {
				kit.Muted(fmt.Sprintf(o.Number, a.ID)).Style(s.Font("monospace"), rem(0.62), fullLine, middle)
			}
		})
	})
}

// signed is a name on a line above words.
func signed(top, under string) {
	ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center)).Style(flexible, s.Basis(0)).Children(func() {
		ui.Text(top).Style(rem(0.8), bold, fullLine, middle)
		ui.Box().Style(filled, s.Height(1), s.Background(s.Palette.Border))
		kit.Muted(under).Style(rem(0.66), fullLine, middle)
	})
}
