package code

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	packageHead = s.Of(flush, s.Gap(10))
	packageTile = s.Of(middle, square(40))
	packageText = s.Of(down, s.Gap(4))
	statsBase   = s.Of(across, s.Gap(16))
	installBase = s.Of(across, s.Gap(8), s.Padding(4, 4, 4, 12))
)

// Package is a published package.
type Package struct {
	Name, Version, Description, License string
	Downloads                           int
}

// PackageCardOptions are the copy knobs of PackageCard.
type PackageCardOptions struct {
	Copy string
	// Install words the command, "%s" taking name then version.
	Install string
	// Download words the count, "%s" taking it compacted.
	Download string
	// OnCopy runs once the command is on the clipboard.
	OnCopy func()
}

// PackageCard shows a package, stats and install copy; cue Pop.
func PackageCard(p Package, o PackageCardOptions) ui.Element {
	if p.Name == "" || p.Version == "" || p.Downloads < 0 {
		panic(fmt.Sprintf("code: PackageCard %q needs a name, a version and downloads", p.Name))
	}
	def(&o.Copy, "Copy install")
	def(&o.Install, "go get %s@%s")
	def(&o.Download, "%s downloads")
	cmd := fmt.Sprintf(o.Install, p.Name, p.Version)
	root := kit.Card().Style(fill, s.Gap(kit.Space(3)), s.Padding(kit.Space(3))).Label(p.Name)
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
		ui.Row().BaseStyle(packageHead).Style(fill).Children(func() {
			ui.Box().BaseStyle(packageTile).Style(rounded(), tinted, s.AlignSelf(s.Start)).Children(func() { ui.Icon(iconPackage).Style(square(20)) })
			ui.Column().BaseStyle(packageText).Style(grows).Children(func() {
				ui.Row().BaseStyle(snippetHead).Style(fill).Children(func() {
					ui.Text(p.Name).Style(mono, bold, grows, single, font(0.9))
					kit.Chip(p.Version, s.Palette.Accent)
				})
				if p.Description != "" {
					kit.Muted(p.Description).Style(font(0.85))
				}
			})
		})
		ui.Row().BaseStyle(statsBase).Children(func() {
			stat := func(glyph, text string) {
				ui.Row().BaseStyle(sideFace).Style(muted).Children(func() {
					ui.Icon(icon.Must(glyph)).Style(square(14))
					ui.Text(text).Style(fixed, font(0.8))
				})
			}
			stat("download", fmt.Sprintf(o.Download, compact(p.Downloads)))
			if p.License != "" {
				stat("scale", p.License)
			}
		})
		ui.Row().BaseStyle(installBase).Style(fill, rounded(), s.Background(s.Palette.Surface), framed).Children(func() {
			ui.Text("$").Style(mono, bold, s.TextColor(s.Palette.Success), font(0.8))
			ui.Text(cmd).Style(mono, grows, single, font(0.8))
			button.CopyButton(o.Copy, cmd, copied(o.OnCopy, func() { kit.Log("PackageCard", "copied") }))
		})
	})
}
