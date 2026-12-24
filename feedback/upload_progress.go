package feedback

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Upload is a file name and progress, 0 to 1.
type Upload struct {
	// ID stays the same for the life of an upload.
	ID, Name string
	Progress float64
}

var uploadMotion = s.Of(ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true}), s.Exit(s.Collapse(true), s.Opacity(0)))

func uploadID(u Upload) string { return u.ID }

// UploadProgress is file rows with bars that come and go.
func UploadProgress[V ui.ListValue[Upload]](uploads V) ui.Element {
	needed("UploadProgress", "", "uploads", uploads)
	all := tabled(uploads, "feedback: UploadProgress", uploadID, func(list []Upload) {
		names := make([]string, len(list))
		for i, u := range list {
			inUnit("UploadProgress", u.Progress)
			if u.Name == "" || slices.Contains(names[:i], u.Name) {
				panic("feedback: UploadProgress needs distinct file names")
			}
			names[i] = u.Name
		}
	})
	file, check := icon.Must("file"), icon.Must("circle-check")
	return ui.Column().BaseStyle(s.Gap(12)).Style(filled).Children(func() {
		rows(all, func(_ string, now *ui.Memo[Upload]) {
			name := func() string { return now.Get().Name }
			done := func() bool { return now.Get().Progress == 1 }
			row := ui.Box().BaseStyle(across, s.Gap(12)).Style(filled, uploadMotion)
			kit.Arrive(row, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
				ui.Icon(func() *ui.SVG {
					if done() {
						return check
					}
					return file
				}).ContentTransition(ui.ContentTransition{}).Style(s.Size(16, 16), s.TextColor(func() s.Color {
					if done() {
						return s.Palette.Success
					}
					return s.Palette.TextMuted
				}))
				ui.Column().BaseStyle(s.Gap(4)).Style(s.Grow(1)).Children(func() {
					ui.Row().Children(func() {
						ui.Text(name).Style(s.Grow(1), s.MaxLines(1))
						kit.Numeric(func() string { return fmt.Sprintf("%.0f%%", now.Get().Progress*100) }).
							Style(s.TextColor(s.Palette.TextMuted), s.FontSize(kit.Rem(0.85)))
					})
					ProgressBar(name, func() float64 { return now.Get().Progress })
				})
			})
		})
	})
}
