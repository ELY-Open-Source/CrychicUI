package files

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CompressOptions word the change, "%s" taking the size.
type CompressOptions struct {
	Smaller, Larger, Before, After string
}

// Compress shows sizes before and after compression as two bars.
func Compress(label string, before, after func() int64, o CompressOptions) ui.Element {
	bad := fmt.Sprintf("files: Compress %q needs sizes not below zero", label)
	if label == "" || before == nil || after == nil {
		panic(bad)
	}
	was, now := checked(before, notNegative, bad), checked(after, notNegative, bad)
	def(&o.Smaller, "%s smaller")
	def(&o.Larger, "%s larger")
	def(&o.Before, "Before")
	def(&o.After, "After")
	grew := func() bool { return now.Get() > was.Get() }
	ink := func() s.Color {
		if grew() {
			return s.Palette.Warning
		}
		return s.Palette.Success
	}
	change := func() string {
		if grew() {
			return fmt.Sprintf(o.Larger, sizeLabel(now.Get()-was.Get()))
		}
		return fmt.Sprintf(o.Smaller, sizeLabel(was.Get()-now.Get()))
	}
	biggest := func() float64 { return float64(max(was.Get(), now.Get(), 1)) }
	root := kit.Arrive(card(), kit.From{Y: 4, Fade: 1}, 0).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		kit.CardHead("minimize-2", label, func() { kit.Chip(change, ink) })
		ui.Column().BaseStyle(s.Gap(10), s.Padding(12)).Style(filled).Children(func() {
			bar := func(name string, bytes func() int64, ink func() s.Color) {
				ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
					muted(name, 0.8, whole).BaseStyle(s.Width(56))
					ui.Box().Style(s.Grow(1)).Children(func() {
						progressBar(fixed(name), func() float64 { return float64(bytes()) / biggest() }, ink)
					})
					sizeText(bytes, 0.8, whole, s.TextAlign(s.End)).BaseStyle(s.Width(64))
				})
			}
			bar(o.Before, was.Get, fixed(s.Palette.TextMuted))
			bar(o.After, now.Get, ink)
		})
	})
}

// sizeLabel is a byte size in decimal units, as Bytes.
func sizeLabel(n int64) string {
	units := [...]string{"B", "KB", "MB", "GB", "TB"}
	v, u := float64(n), 0
	for v >= 1000 && u < len(units)-1 {
		v /= 1000
		u++
	}
	if u == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f %s", v, units[u])
}
