package account

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ExportStatus is where a data export stands.
type ExportStatus int

const (
	ExportIdle ExportStatus = iota
	ExportPreparing
	ExportReady
)

// DataExportOptions word the card.
type DataExportOptions struct {
	Title, Note, Request, Preparing, Ready, Download string
	// URL follows the finished archive.
	URL func() string
	// OnDownload runs as the archive is opened.
	OnDownload func()
}

// DataExport requests an export with status; cue Success.
func DataExport[P ui.FloatValue](status *ui.Signal[ExportStatus], progress P, o DataExportOptions) ui.Element {
	bad := fmt.Sprintf("account: DataExport %q needs a status and progress in 0..1", o.Title)
	noURL := fmt.Sprintf("account: DataExport %q is ready without a URL", o.Title)
	share := num(progress)
	if status == nil || share == nil {
		panic(bad)
	}
	if o.URL == nil {
		o.URL = always("")
	}
	ui.Effect(func() {
		at, k := status.Get(), share()
		if at < ExportIdle || at > ExportReady || !(k >= 0 && k <= 1) {
			panic(bad)
		}
		if at == ExportReady && o.URL() == "" {
			panic(noURL)
		}
	})
	def(&o.Title, "Export your data")
	def(&o.Note, "Profile, orders, messages and files as a ZIP archive.")
	def(&o.Request, "Request export")
	def(&o.Preparing, "Preparing your archive…")
	def(&o.Ready, "Your archive is ready")
	def(&o.Download, "Download ZIP")
	c := ui.Current()
	root := card(formBase).Role(ui.RoleGroup)
	return root.Children(func() {
		head("database", o.Title, o.Note)
		ui.DynamicOn(status.Get, func(at ExportStatus) {
			state := ui.Column().BaseStyle(s.Gap(12)).Style(filled)
			kit.Arrive(state, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
				switch at {
				case ExportIdle:
					primary(o.Request, "file-archive").Style(filled).OnClick(func() {
						status.Set(ExportPreparing)
						root.SetChanged()
						sound.Play(sound.Success)
						kit.Log("DataExport", "requested")
					})
				case ExportPreparing:
					preparing(o.Preparing, share)
				case ExportReady:
					note("circle-check", o.Ready, s.Palette.Success)
					kit.OnClick(primary(o.Download, "download").Style(filled), sound.Tap, func() {
						c.OpenURL(ui.Untrack(o.URL))
						kit.Log("DataExport", "downloaded")
						if o.OnDownload != nil {
							o.OnDownload()
						}
					})
				}
			})
		})
	})
}

// preparing is a spinner with a percentage over a bar.
func preparing(text string, share func() float64) {
	ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
		turn := ui.Keyframes([]ui.Keyframe{{}, {At: time.Second, Value: 360, Ease: ui.Linear}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		glyph("loader-circle", 16).Style(s.TextColor(s.Palette.Accent), ui.LivePose(ui.AnimatedPose{Rotate: turn}))
		ui.Text(text).Style(size(0.85), rest)
		kit.Numeric(func() string { return fmt.Sprintf("%.0f%%", share()*100) }).Style(size(0.78), bold, kept)
	})
	meter(func() float32 { return float32(share()) }, always(s.Palette.Accent))
}
