package button

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// UploadButton accepts a dropped path and shows progress.
func UploadButton[L ui.StringValue, F ui.FloatValue](label L, path *ui.Signal[string], progress F, onClick func()) ui.Element {
	if path == nil {
		panic("button: UploadButton needs a path")
	}
	root := progressButton("UploadButton", label, progress, onClick)
	return root.OnFileDrop(func(files []string) {
		if len(files) == 0 {
			return
		}
		sound.Play(sound.Drop)
		kit.Log("UploadButton", "dropped", "count", len(files))
		if path.Peek() != files[0] {
			path.Set(files[0])
			root.SetChanged()
		}
	})
}
