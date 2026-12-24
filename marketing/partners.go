package marketing

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Partner is one tile; Text shows in the top tier.
type Partner struct{ ID, Name, Icon, Text string }

// PartnerTier is a named group of partners, top tier first.
type PartnerTier struct {
	ID, Name string
	Partners []Partner
}

// PartnersOptions word the section.
type PartnersOptions struct{ Title, Text string }

// Partners shows partner tiers, the top one larger.
func Partners(tiers []PartnerTier, o PartnersOptions) ui.Element {
	if len(tiers) == 0 {
		panic(fmt.Sprintf("marketing: Partners %q needs tiers", o.Title))
	}
	var all []Partner
	for _, tier := range tiers {
		if len(tier.Partners) == 0 {
			panic(fmt.Sprintf("marketing: Partners tier %q needs partners", tier.Name))
		}
		for _, p := range tier.Partners {
			if blank(p.Icon) {
				panic(fmt.Sprintf("marketing: Partners partner %q needs an icon", p.Name))
			}
			all = append(all, p)
		}
	}
	distinct("Partners", o.Title, tiers, func(t PartnerTier) string { return t.Name }, func(t PartnerTier) string { return t.ID })
	distinct("Partners", o.Title, all, func(p Partner) string { return p.Name }, func(p Partner) string { return p.ID })
	ranks := [3]s.Color{s.Palette.Warning, s.Palette.TextMuted, s.Palette.Accent}
	return section(20).Children(func() {
		heading(always(o.Title), o.Text)
		for r, tier := range tiers {
			ink := ranks[min(r, len(ranks)-1)]
			ui.Column().BaseStyle(s.Gap(10)).Style(filled).Children(func() {
				ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
					glyph("medal", 16).Style(s.TextColor(ink))
					say(tier.Name, 0.88, bold, restLine)
					kit.Chip(strconv.Itoa(len(tier.Partners)), ink)
				})
				ui.Box().BaseStyle(wrapping, s.Gap(10)).Style(filled).Children(func() {
					arrive := kit.Stagger()
					for _, p := range tier.Partners {
						arrive(partnerBox(p, ink, r == 0))
					}
				})
			})
		}
	})
}

// partnerBox is one partner, larger and tinted at the top.
func partnerBox(p Partner, ink s.Color, top bool) ui.Element {
	basis, side := float32(30), float32(8)
	look := s.Of(edged, s.Background(s.Palette.Background))
	if top {
		basis, side = 48, 11
		look = s.Of(s.BorderWidth(1), s.BorderColor(ink.Alpha(0.4)), s.Background(mixed(s.Palette.Background, ink, 0.05)))
	}
	return ui.Box().BaseStyle(across, s.Gap(10), s.Padding(12)).
		Style(flexible, s.Basis(kit.Space(basis)), s.Radius(kit.Radius(1.5)), look).Children(func() {
		tile(p.Icon, ink, side)
		ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
			say(p.Name, 0.84, bold, filled)
			if top && p.Text != "" {
				mute(p.Text, 0.74, filled)
			}
		})
	})
}
