package files

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestFilePreview(t *testing.T) {
	item := FileItem{Name: "note.txt", Size: 4, Modified: time.Now()}
	show := func(label, content string, img *ui.Bitmap) *ui.Tester {
		it := item
		return open(t, func() { FilePreview(label, it, content, img, FilePreviewOptions{}) }, 500, 350)
	}
	if tt := show("Preview", "text", nil); !tt.HasText("text") {
		t.Errorf("texts %q", tt.Texts())
	}
	item.Name = "photo.png"
	show("Image", "", ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2))))
	item.Name = "archive.zip"
	if info := show("Info", "", nil); !info.HasText("archive.zip") || !info.HasText("ZIP file") {
		t.Errorf("texts %q", info.Texts())
	}
	item.Dir = true
	item.Name = "photos.png"
	if folder := show("Folder", "", nil); !folder.HasText("photos.png") || !folder.HasText("Folder") {
		t.Errorf("folder preview %q", folder.Texts())
	}
	panics(t, `files: FilePreview "Bad" needs image data for "x.png"`, func() {
		FilePreview("Bad", FileItem{Name: "x.png"}, "", nil, FilePreviewOptions{})
	})
}
