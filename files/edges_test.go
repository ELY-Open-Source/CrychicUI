package files

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTrashTellsFoldersApart(t *testing.T) {
	at := time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)
	items := []FileItem{
		{ID: "f", Name: "report.pdf", Size: 1, Modified: at, Path: "Finance"},
		{ID: "m", Name: "report.pdf", Size: 2, Modified: at, Path: "Marketing"},
	}
	tt := open(t, func() { Trash("Trash", items, func(string) {}, TrashOptions{}) }, 500, 300)
	if !tt.HasText("Finance") || !tt.HasText("Marketing") {
		t.Fatalf("texts %q", tt.Texts())
	}
	panics(t, `files: Trash "x" has two files named "report.pdf" in "Finance"`, func() {
		Trash("x", []FileItem{items[0], items[0]}, func(string) {}, TrashOptions{})
	})
}

func TestUploadedNeverOverflows(t *testing.T) {
	for _, u := range []UploadItem{
		{Name: "a", Size: math.MaxInt64, Progress: 1},
		{Name: "b", Size: math.MaxInt64, Progress: 0.5},
		{Name: "c", Size: 10, Progress: 0.37},
	} {
		got := uploaded(u)
		if got < 0 || got > u.Size || u.Progress == 1 && got != u.Size {
			t.Errorf("uploaded(%+v) = %d", u, got)
		}
	}
	uploads := listed(UploadItem{ID: "d", Name: "disk.img", Size: math.MaxInt64, Progress: 1})
	ui.Render(func() { UploadList("Uploads", uploads, UploadListOptions{}) }, 500, 300, 1)
}

func TestRecentFilesSelectionAnimates(t *testing.T) {
	opened := none()
	tt := open(t, func() { RecentFiles("Recent", sampleFiles(), opened, RecentFilesOptions{}) }, 500, 250)
	change(tt, opened, "a")
	if !animating(tt) {
		t.Error("the selection color snaps")
	}
}
