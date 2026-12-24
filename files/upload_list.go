package files

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UploadItem is one upload, its size and completion fraction.
type UploadItem struct {
	// ID stays the same for the life of an upload.
	ID, Name string
	Size     int64
	Progress float64
}

// UploadListOptions word the uploads.
type UploadListOptions struct {
	Cancel, Empty, Of, Done string
}

// uploaded is the bytes sent, exact when done, never overflowing.
func uploaded(u UploadItem) int64 {
	f := float64(u.Size) * u.Progress
	if f >= float64(u.Size) {
		return u.Size
	}
	return int64(f)
}

var cancelLook = s.Of(round, s.TextColor(s.Palette.TextMuted),
	s.Hover(s.Background(s.Palette.Danger.Alpha(0.12)), s.TextColor(s.Palette.Danger)))

// UploadList shows upload bars with cancel; cue Close.
func UploadList(label string, uploads *ui.Signal[[]UploadItem], o UploadListOptions) ui.Element {
	if label == "" || uploads == nil {
		panic(fmt.Sprintf("files: UploadList %q needs a label and uploads", label))
	}
	all := tabled("UploadList", label, uploads.Get, func(u UploadItem) string { return u.ID }, func(now []UploadItem) {
		seen := map[string]bool{}
		for _, u := range now {
			if u.Name == "" || seen[u.Name] || u.Size < 0 || !(u.Progress >= 0 && u.Progress <= 1) || math.IsInf(u.Progress, 0) {
				panic(fmt.Sprintf("files: UploadList %q upload %q needs a unique name, a size and progress in [0,1]", label, u.Name))
			}
			seen[u.Name] = true
		}
	})
	def(&o.Cancel, "Cancel")
	def(&o.Empty, "No uploads")
	def(&o.Of, "of")
	def(&o.Done, "Done")
	some := func() bool { return len(all.Get().ids) > 0 }
	root, stagger := card().Role(ui.RoleList).Label(label), kit.Stagger()
	cancel := func(id string) {
		next := slices.DeleteFunc(slices.Clone(uploads.Peek()), func(u UploadItem) bool { return u.ID == id })
		if len(next) == len(uploads.Peek()) {
			return
		}
		uploads.Set(next)
		root.SetChanged()
		sound.Play(sound.Close)
		kit.Log("UploadList", "canceled", "left", len(next))
	}
	return root.Children(func() {
		kit.CardHead("cloud-upload", label, func() {
			ui.Show(some, func() {
				kit.Numeric(func() string {
					now, total := uploads.Get(), 0.0
					for _, u := range now {
						total += u.Progress
					}
					return strconv.Itoa(int(total/float64(max(len(now), 1))*100+0.5)) + "%"
				}).Style(s.FontSize(kit.Rem(0.75)), bold, s.TextColor(s.Palette.Accent))
			})
		})
		ui.Column().BaseStyle(s.Gap(4), s.Padding(8)).Style(filled).Children(func() {
			ui.Show(func() bool { return !some() }, func() { nothing("cloud-upload", o.Empty, s.Padding(12)) })
			rows(all, func(id string, now *ui.Memo[UploadItem]) {
				row := ui.Box().BaseStyle(across, s.Gap(10), s.Padding(6)).Style(filled, rowExit, s.Radius(kit.Radius(1)))
				stagger(row).Children(func() { uploadRow(now, o, func() { cancel(id) }) })
			})
		})
	})
}

// uploadRow is one upload's icon, bar, sizes and end.
func uploadRow(now *ui.Memo[UploadItem], o UploadListOptions, cancel func()) {
	name := func() string { return now.Get().Name }
	done := func() bool { return now.Get().Progress == 1 }
	fileTile(func() FileItem { return FileItem{Name: name()} }, kit.Space(8))
	ui.Column().BaseStyle(s.Gap(4)).Style(grown).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			text(name, 0.85, grown, single)
			kit.Numeric(func() string { return strconv.Itoa(int(now.Get().Progress*100)) + "%" }).
				Style(s.FontSize(kit.Rem(0.75)), s.TextColor(s.Palette.TextMuted), whole)
		})
		progressBar(name, func() float64 { return now.Get().Progress }, func() s.Color {
			if done() {
				return s.Palette.Success
			}
			return s.Palette.Accent
		})
		ui.Box().BaseStyle(across, s.Gap(4)).Children(func() {
			sizeText(func() int64 { return uploaded(now.Get()) }, 0.7)
			muted(o.Of, 0.7)
			sizeText(func() int64 { return now.Get().Size }, 0.7)
		})
	})
	ui.Show(done, func() {
		mark("circle-check", 18, s.TextColor(s.Palette.Success)).Label(func() string { return o.Done + " " + name() })
	}, func() {
		label := func() string { return o.Cancel + " " + name() }
		b := ui.ButtonBase().Label(label).Tooltip(label).BaseStyle(center, s.Size(28, 28)).Style(cancelLook)
		kit.Press(b).OnClick(cancel).Children(func() { mark("x", 14) })
	})
}
