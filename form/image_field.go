package form

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageFieldOptions tune an ImageField.
type ImageFieldOptions struct {
	// Empty, Choose, Replace and Remove are caller copy.
	Empty, Choose, Replace, Remove string
}

// ImageField previews the caller's decoded image; onPick opens its picker.
func ImageField(label string, path *ui.Signal[string], preview func() *ui.Bitmap, onPick func(), o ImageFieldOptions) ui.Element {
	if label == "" || path == nil {
		panic("form: ImageField needs a label and a path")
	}
	needs("ImageField", "onPick", onPick)
	def(&o.Empty, "Drop an image")
	def(&o.Choose, "Choose image")
	def(&o.Replace, "Replace")
	def(&o.Remove, "Remove image")
	over, none := ui.NewSignal(false), func() bool { return path.Get() == "" }
	root := ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Role(ui.RoleGroup).Label(label).OnFileDragOver(over.Set)
	takes(root, path, "ImageField")
	return root.Children(func() {
		ui.Box().BaseStyle(centered, s.Size(80, 80)).Style(eased, s.Radius(kit.Radius(1)), s.Overflow(s.Clip),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.When(over, s.BorderColor(s.Palette.Accent))).Children(func() { picture(preview) })
		ui.Column().BaseStyle(s.Gap(8)).Style(share).Children(func() {
			ui.Show(none, func() { kit.Muted(o.Empty) })
			ui.Box().BaseStyle(rowBase).Children(func() {
				plain(func() string {
					if none() {
						return o.Choose
					}
					return o.Replace
				}, sound.Open, onPick)
				ui.Show(none, func() {}, func() {
					plain(o.Remove, sound.Delete, func() {
						path.Set("")
						root.SetChanged()
						kit.Log("ImageField", "removed")
					})
				})
			})
		})
	})
}

// picture is the preview, or an icon without one.
func picture(preview func() *ui.Bitmap) {
	var last *ui.Bitmap
	now := ui.NewMemo(func() *ui.Bitmap {
		if preview == nil {
			return nil
		}
		return preview()
	})
	ui.Show(func() bool { return now.Get() != nil }, func() {
		ui.Image(func() ui.ImageSource {
			if b := now.Get(); b != nil {
				last = b
			}
			return last
		}).Fit(ui.Cover).ContentTransition(ui.ContentTransition{}).Style(filled, s.Height(s.Fill))
	}, func() {
		ui.Icon(icon.Must("image")).Style(small, s.TextColor(s.Palette.TextMuted))
	})
}
