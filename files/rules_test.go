package files

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestTwinIDsPanic(t *testing.T) {
	twin := []FileItem{{ID: "1", Name: "a"}, {ID: "1", Name: "b"}}
	const tail = ` duplicate key 1 (keys must be unique)`
	panics(t, `files: FileGrid "x"`+tail, func() { FileGrid("x", twin, none(), FileGridOptions{}) })
	panics(t, `files: Trash "x"`+tail, func() { Trash("x", twin, func(string) {}, TrashOptions{}) })
	panics(t, `files: ZipList "x"`+tail, func() {
		ZipList("x", []ZipEntry{{ID: "1", Name: "a"}, {ID: "1", Name: "b"}}, none(), ZipListOptions{})
	})
	panics(t, `files: FileTypeFilter "x"`+tail, func() {
		FileTypeFilter("x", []TypeCount{{ID: "1", Kind: "a"}, {ID: "1", Kind: "b"}}, none())
	})
	panics(t, `files: Storage "x"`+tail, func() {
		Storage("x", []StoragePart{{"1", "a", 1}, {"1", "b", 1}}, bytesOf(9), StorageOptions{})
	})
	panics(t, `files: ShareDialog "x"`+tail, func() {
		ShareDialog("x", []SharePerson{{"1", "a", "", "r"}, {"1", "b", "", "r"}}, "l", ShareDialogOptions{})
	})
	panics(t, `files: UploadList "x"`+tail, func() {
		UploadList("x", listed(UploadItem{ID: "1", Name: "a"}, UploadItem{ID: "1", Name: "b"}), UploadListOptions{})
	})
}

func TestBadValuesPanic(t *testing.T) {
	panics(t, `files: FileGrid "x" needs a selection or -1`, func() { FileGrid("x", twoFiles, ui.NewSignal("gone"), FileGridOptions{}) })
	panics(t, "files: FileGrid needs a label and files", func() { FileGrid("x", []FileItem{}, none(), FileGridOptions{}) })
	panics(t, `files: PathBar "x" needs a path and a position`, func() { PathBar("x", []string{"a"}, ui.NewSignal(1)) })
	panics(t, `files: Permissions "x" needs a label and a known role`, func() {
		Permissions("x", ui.NewSignal(PermissionRole(9)), PermissionsOptions{})
	})
	panics(t, "files: SelectBar needs a positive count and a known action, got 0", func() {
		SelectBar(0, func(SelectAction) {}, SelectBarOptions{})
	})
	panics(t, `files: Starred "x" needs one flag per file`, func() { Starred("x", twoFiles, listed("gone"), StarredOptions{}) })
}

func TestAnotherSpacing(t *testing.T) {
	th := ui.LightTheme()
	th.Spacing = 6
	var c *ui.Context
	view := func() {
		c = ui.Current()
		FileIcon("Makefile", FileIconOptions{})
	}
	plain := open(t, view, 200, 200)
	wide := uitest.Open(t, uitest.Padded(view), 200, 200)
	c.SetTheme(th)
	uitest.Rests(t, wide, "spacing")
	if a, b := uitest.Find(t, plain, "Makefile"), uitest.Find(t, wide, "Makefile"); b.W != a.W*6/ui.LightTheme().Spacing {
		t.Errorf("tile %v wide, then %v at a spacing of 6", a.W, b.W)
	}
}
