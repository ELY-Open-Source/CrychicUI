package marketing

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Link is a labeled URL.
type Link struct{ ID, Label, URL string }

// FooterColumn is a titled group of links.
type FooterColumn struct {
	ID, Title string
	Links     []Link
}

// Social is an icon link to a profile.
type Social struct{ ID, Label, Icon, URL string }

// SiteFooterOptions word the footer.
type SiteFooterOptions struct {
	Tagline, Legal string
	Socials        []Social
	// Opened receives the last opened URL.
	Opened *ui.Signal[string]
}

var (
	footerLine = s.Of(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	footerLink = s.Of(snappy, muted, s.Hover(accented))
)

// SiteFooter shows links, socials and legal text; cue Tap.
func SiteFooter(brand string, columns []FooterColumn, o SiteFooterOptions) ui.Element {
	if blank(brand) || len(columns) == 0 {
		panic(fmt.Sprintf("marketing: SiteFooter %q needs a brand and link columns", brand))
	}
	for _, col := range columns {
		for _, l := range col.Links {
			if l.URL == "" {
				panic(fmt.Sprintf("marketing: SiteFooter link %q needs a URL", l.Label))
			}
		}
		distinct("SiteFooter", brand, col.Links, func(l Link) string { return l.Label }, func(l Link) string { return l.ID })
	}
	distinct("SiteFooter", brand, columns, func(f FooterColumn) string { return f.Title }, func(f FooterColumn) string { return f.ID })
	for _, so := range o.Socials {
		if so.Icon == "" || so.URL == "" {
			panic(fmt.Sprintf("marketing: SiteFooter social %q needs an icon and a URL", so.Label))
		}
	}
	distinct("SiteFooter", brand, o.Socials, func(so Social) string { return so.Label }, func(so Social) string { return so.ID })
	c := ui.Current()
	root := ui.Column().BaseStyle(s.Gap(20), s.Padding(24, 20)).Style(footerLine).Role(ui.RoleGroup)
	opens := func(b ui.Element, url string, args ...any) {
		kit.OnClick(b, sound.Tap, func() {
			c.OpenURL(url)
			if o.Opened != nil {
				o.Opened.Set(url)
			}
			root.SetChanged()
			kit.Log("SiteFooter", "opened", args...)
		})
	}
	return root.Children(func() {
		ui.Box().BaseStyle(wrapping, s.Gap(24)).Style(filled).Children(func() {
			ui.Column().BaseStyle(s.Gap(8)).Style(s.Grow(2), s.MinWidth(0), s.Basis(kit.Space(50))).Children(func() {
				ui.Box().BaseStyle(across, s.Gap(8)).Children(func() {
					tile("sparkles", s.Palette.Accent, 8)
					say(brand, 1, bold, kept, line).BaseStyle(s.MaxWidth(240))
				})
				if o.Tagline != "" {
					mute(o.Tagline, 0.8, filled)
				}
				ui.Box().BaseStyle(wrapping, s.Gap(6), s.Padding(4, 0, 0, 0)).Children(func() {
					for i, so := range o.Socials {
						opens(arrow(so.Label, so.Icon), so.URL, "social", i)
					}
				})
			})
			arrive := kit.Stagger()
			for i, col := range columns {
				group := ui.Column().BaseStyle(s.Gap(4), s.Align(s.Start)).Style(flexible, s.Basis(kit.Space(28)))
				arrive(group).Children(func() {
					say(col.Title, 0.78, bold, fullLine).BaseStyle(s.Padding(0, 0, 4, 0))
					for j, l := range col.Links {
						b := ui.ButtonBase().BaseStyle(across, s.Padding(2, 0)).Style(footerLink, s.MinWidth(0)).Label(l.Label)
						opens(b, l.URL, "column", i, "link", j)
						b.Children(func() { say(l.Label, 0.8, line) })
					}
				})
			}
		})
		if o.Legal != "" {
			mute(o.Legal, 0.72, footerLine).BaseStyle(s.Padding(16, 0, 0, 0))
		}
	})
}
