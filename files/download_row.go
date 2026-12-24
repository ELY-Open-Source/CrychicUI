package files

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DownloadRowOptions word the download.
type DownloadRowOptions struct {
	Open, Of, Done string
	// Left words the time to go, "%s" taking FormatLeft.
	Left       string
	FormatLeft func(seconds float64) string
}

// leftText words seconds to wait: 45s, 12m 4s, 9d.
func leftText(secs float64) string {
	s := math.Floor(secs)
	switch {
	case s < 60:
		return fmt.Sprintf("%.0fs", s)
	case s < 3600:
		return fmt.Sprintf("%.0fm %.0fs", math.Floor(s/60), math.Mod(s, 60))
	case s < 48*3600:
		return fmt.Sprintf("%.0fh %.0fm", math.Floor(s/3600), math.Floor(math.Mod(s, 3600)/60))
	}
	return fmt.Sprintf("%.0fd", math.Floor(s/86400))
}

// DownloadRow shows progress, speed and time left; cue Success.
func DownloadRow[P ui.FloatValue](item FileItem, progress P, speed func() int64, opened *ui.Signal[bool], o DownloadRowOptions) ui.Element {
	validFile("DownloadRow", item)
	bad := fmt.Sprintf("files: DownloadRow %q needs progress in [0,1], a speed and bound state", item.Name)
	if kit.IsNil(progress) || speed == nil || opened == nil {
		panic(bad)
	}
	share := checked(number(progress), func(v float64) bool { return v >= 0 && v <= 1 }, bad)
	pace := checked(speed, notNegative, bad)
	def(&o.Open, "Open")
	def(&o.Of, "of")
	def(&o.Done, "Done")
	def(&o.Left, "%s left")
	if o.FormatLeft == nil {
		o.FormatLeft = leftText
	}
	done := func() bool { return share.Get() >= 1 }
	got := func() int64 { return uploaded(UploadItem{Size: item.Size, Progress: share.Get()}) }
	ink := func() s.Color {
		if done() {
			return s.Palette.Success
		}
		return s.Palette.Accent
	}
	root := card().BaseStyle(across, s.Gap(10), s.Padding(10, 12)).Role(ui.RoleGroup).Label(item.Name)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		fileTile(fixed(item), kit.Space(9))
		ui.Column().BaseStyle(s.Gap(4)).Style(grown).Children(func() {
			text(item.Name, 0.85, bold, filled, single)
			progressBar(fixed(item.Name), share.Get, ink)
			ui.Box().BaseStyle(across, s.Gap(4)).Children(func() {
				ui.Show(done, func() {
					mark("circle-check", 12, s.TextColor(s.Palette.Success))
					text(o.Done, 0.75, s.TextColor(s.Palette.Success))
					between(0.75)
					sizeText(fixed(item.Size), 0.75)
				}, func() {
					sizeText(got, 0.75)
					muted(o.Of, 0.75)
					sizeText(fixed(item.Size), 0.75)
					between(0.75)
					ui.Row().Children(func() {
						sizeText(pace.Get, 0.75)
						muted("/s", 0.75)
					})
					ui.Show(func() bool { return pace.Get() > 0 }, func() {
						between(0.75)
						muted(func() string {
							return fmt.Sprintf(o.Left, o.FormatLeft(float64(item.Size-got())/float64(max(pace.Get(), 1))))
						}, 0.75, whole)
					})
				})
			})
		})
		ui.Show(done, func() {
			solid(o.Open, func() {
				if opened.Peek() {
					return
				}
				opened.Set(true)
				root.SetChanged()
				sound.Play(sound.Success)
				kit.Log("DownloadRow", "opened")
			}).Style(kit.Pop)
		})
	})
}
