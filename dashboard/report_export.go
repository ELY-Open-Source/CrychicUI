package dashboard

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReportExportOptions word the card; Done takes the format.
type ReportExportOptions struct{ Title, Export, Done string }

var (
	formatBase = s.Of(middle, s.Gap(6), s.Padding(10, 4))
	formatLook = s.Of(s.MinWidth(0), s.BorderWidth(1), s.BorderColor(s.Palette.Border), lit,
		s.Checked(s.Background(s.Palette.Accent.Alpha(0.1)), s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Accent)))
	exportBase = s.Of(middle, s.Direction(s.Horizontal), s.Gap(8), s.Padding(10))
	exportLook = s.Of(filled, s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Accent), s.Hover(s.Background(s.Palette.AccentHover)))
	readyBase  = s.Of(across, s.Gap(8), s.Padding(8, 12))
	readyLook  = s.Of(filled, s.Background(s.Palette.Success.Alpha(0.1)), s.TextColor(s.Palette.Success))
)

// ReportExport picks a format and exports; cue Success.
func ReportExport[V ui.ListValue[string]](format *ui.Signal[string], formats V, exported *ui.Signal[bool], onExport func(), o ReportExportOptions) ui.Element {
	const bad = "dashboard: ReportExport needs a format, formats and an exported flag"
	if format == nil || exported == nil {
		panic(bad)
	}
	if onExport == nil {
		panic("dashboard: ReportExport requires non-nil onExport")
	}
	same := func(name string) string { return name }
	list := listed(items[string](formats), same, "dashboard: ReportExport", func(all []string) {
		if len(all) == 0 {
			panic(bad)
		}
		unique("ReportExport", all)
		if !slices.Contains(all, format.Get()) {
			panic(fmt.Sprintf("dashboard: ReportExport format %q is not among %q", format.Get(), all))
		}
	})
	def(&o.Title, "Export report")
	def(&o.Export, "Export")
	def(&o.Done, "%s report ready")
	root := card()
	choose := func(name string) {
		if format.Peek() == name {
			return
		}
		format.Set(name)
		exported.Set(false)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("ReportExport", "format", "index", slices.Index(list.all.Peek(), name))
	}
	export := func() {
		if !exported.Peek() {
			exported.Set(true)
			root.SetChanged()
		}
		kit.Log("ReportExport", "exported", "index", slices.Index(list.all.Peek(), format.Peek()))
		onExport()
	}
	return root.Children(func() {
		kit.CardHead("download", o.Title, nil)
		stack(bodyBase).Children(func() {
			tracks := s.Columns(func() s.TrackList { return s.Repeat(min(len(list.all.Get()), 4), s.Fr(1)) })
			ui.Box().BaseStyle(s.Gap(8)).Style(filled, tracks).Children(func() {
				arrive := kit.Stagger()
				list.each(func(name string, _ func() string, _ func() int) {
					b := kit.Press(ui.ButtonBase().BaseStyle(formatBase).Style(formatLook, s.Radius(kit.Radius(1)))).Label(name)
					b.Checked(func() bool { return format.Get() == name }).OnClick(func() { choose(name) })
					arrive(b).Children(func() {
						glyph(formatGlyph(name), 20)
						ui.Text(name).BaseStyle(s.MaxWidth(120)).Style(rem(0.8), bold, s.SingleLine(true))
					})
				})
			})
			ui.Show(exported, func() {
				ready := ui.Box().BaseStyle(readyBase).Style(readyLook, s.Radius(kit.Radius(1)))
				kit.Arrive(ready, kit.From{Scale: 0.95, Fade: 1}, 0).Children(func() {
					glyph("circle-check", 16)
					ui.Text(func() string { return fmt.Sprintf(o.Done, format.Get()) }).Style(rem(0.85), bold, flexible)
				})
			})
			b := kit.Press(ui.ButtonBase().BaseStyle(exportBase).Style(exportLook, s.Radius(kit.Radius(1)))).Label(o.Export)
			kit.OnClick(b, sound.Success, export).Children(func() {
				glyph("download", 16)
				ui.Text(o.Export).Style(bold, kept)
			})
		})
	})
}

// formatGlyph is a file icon for a format name.
func formatGlyph(format string) string {
	switch strings.ToLower(format) {
	case "csv", "xlsx", "xls":
		return "file-spreadsheet"
	case "json":
		return "file-json"
	case "png", "jpg", "svg":
		return "file-image"
	case "pdf":
		return "file-text"
	}
	return "file"
}
