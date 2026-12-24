package files

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DropzoneOptions word the drop area.
type DropzoneOptions struct {
	Prompt, Detail string
	// One and Many word the dropped count, "%d" taking it.
	One, Many string
	Height    float32
}

// Dropzone takes dropped file paths; its border wakes; cue Drop.
func Dropzone(label string, paths *ui.Signal[[]string], o DropzoneOptions) ui.Element {
	if label == "" || paths == nil {
		panic(fmt.Sprintf("files: Dropzone %q needs a label and paths", label))
	}
	def(&o.Prompt, "Drop files here")
	def(&o.Detail, "Files keep their full paths")
	def(&o.One, "%d file added")
	def(&o.Many, "%d files added")
	height, corner := tileSide("Dropzone", o.Height, kit.Space(36)), kit.Radius(1)
	above := ui.NewSignal(false)
	over := ui.AnimateTo(func() float32 { return unit(above.Get()) }, ui.Snappy)
	root := ui.Column().BaseStyle(middle, s.Gap(8)).Role(ui.RoleGroup).Label(label).OnFileDragOver(above.Set).
		Style(filled, s.Height(height), s.Radius(corner), s.Background(mixed(s.Palette.Surface, s.Palette.Accent.Alpha(0.08), over.Get)))
	line := mixed(s.Palette.Border, s.Palette.Accent, over.Get)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		wide := ui.Untrack(corner)
		kit.Inside(wide, func(p *ui.Painter, r ui.Rect) {
			p.StrokeDashed(ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1}, ui.Untrack(line), wide, 1+over.Peek())
		})(p, r)
	})
	ui.Effect(func() {
		line()
		corner()
		root.Repaint()
	})
	root.OnFileDrop(func(files []string) {
		if len(files) == 0 {
			return
		}
		paths.Set(append(append([]string(nil), paths.Peek()...), files...))
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("Dropzone", "dropped", "count", len(files))
	})
	return root.Children(func() {
		bob, rise := looping(above.Get, 900*time.Millisecond, ui.EaseInOut, 1), kit.Space(1)
		lift := func() float32 { return -rise() * over.Get() * (1 - 2*abs(bob.Get()-0.5)) }
		ui.Box().BaseStyle(center, s.Size(44, 44)).Style(round, s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent),
			s.Y(lift), s.Scale(func() float32 { return 1 + 0.08*over.Get() })).Children(func() { mark("cloud-upload", 20) })
		ui.Text(o.Prompt).Style(bold)
		muted(o.Detail, 0.8)
		ui.Show(func() bool { return len(paths.Get()) > 0 }, func() {
			kit.Chip(func() string {
				if n := len(paths.Get()); n != 1 {
					return fmt.Sprintf(o.Many, n)
				}
				return fmt.Sprintf(o.One, 1)
			}, s.Palette.Success)
		})
	})
}

// mixed is from tinted toward to by k.
func mixed(from, to s.Color, k func() float32) func() s.Color {
	c := ui.Current()
	return func() s.Color {
		t := c.Theme()
		return t.Resolve(from).Mix(t.Resolve(to), k())
	}
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
