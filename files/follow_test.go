package files

import (
	"bytes"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// outside checks that view follows the app in silence.
func outside[T any](t *testing.T, name string, a, b T, view func(v *ui.Signal[T]) ui.Element) {
	t.Helper()
	changed := 0
	show := func(v *ui.Signal[T]) *ui.Tester {
		return open(t, func() { view(v).OnChange(func() { changed++ }) }, 520, 360)
	}
	v := ui.NewSignalFunc(a, nil)
	tt := show(v)
	old, before := bytes.Clone(tt.Image().Pix), uitest.Baseline()
	change(tt, v, b)
	uitest.Rests(t, tt, name)
	now := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(old, now) {
		t.Errorf("%s: a value the app sets does not show", name)
	}
	if !bytes.Equal(now, show(ui.NewSignalFunc(b, nil)).Image().Pix) {
		t.Errorf("%s: differs from a view made with the value", name)
	}
	if changed != 0 {
		t.Errorf("%s: an app change ran OnChange", name)
	}
	uitest.Cues(t, before)
}

var (
	day      = time.Date(2026, 10, 24, 9, 0, 0, 0, time.UTC)
	twoFiles = []FileItem{{ID: "z", Name: "z.txt", Size: 1, Modified: day}, {ID: "a", Name: "a.go", Size: 2, Modified: day}}
	twoZips  = []ZipEntry{{"z", "z.txt", 100, 40}, {"a", "a.go", 100, 60}}
	twoTypes = []TypeCount{{"t", "Text", "a.txt", 2}, {"g", "Go", "a.go", 1}}
	twoCols  = [][]string{{"Finance", "Marketing"}, {"Reports"}}
)

func TestComponentsFollowTheirValue(t *testing.T) {
	type id = *ui.Signal[string]
	images := sampleImages()
	for name, view := range map[string]func(v id) ui.Element{
		"FileList":    func(v id) ui.Element { return FileList("L", twoFiles, v, ui.NewSignal(SortName), FileListOptions{}) },
		"FileGrid":    func(v id) ui.Element { return FileGrid("L", twoFiles, v, FileGridOptions{}) },
		"Thumbs":      func(v id) ui.Element { return Thumbs("L", twoFiles, ui.NewSignal(1.0), v, ThumbsOptions{}) },
		"RecentFiles": func(v id) ui.Element { return RecentFiles("L", twoFiles, v, RecentFilesOptions{}) },
		"FileSearch":  func(v id) ui.Element { return FileSearch("L", twoFiles, none(), none(), v, FileSearchOptions{}) },
		"ImageFiles":  func(v id) ui.Element { return ImageFiles("L", images, v) },
		"ZipList":     func(v id) ui.Element { return ZipList("L", twoZips, v, ZipListOptions{}) },
	} {
		outside(t, name, "", "a", view)
		outside(t, name+" off", "a", "", view)
	}
	outside(t, "FileTypeFilter", "", "g", func(v id) ui.Element { return FileTypeFilter("L", twoTypes, v) })
	outside(t, "MoveDialog", "", "Work", func(v id) ui.Element {
		return MoveDialog("L", []string{"Home", "Work"}, v, func(string) {}, MoveDialogOptions{})
	})
	outside(t, "FileSearch query", "", "a.g", func(v id) ui.Element {
		return FileSearch("L", twoFiles, v, none(), none(), FileSearchOptions{})
	})
	outside(t, "FileSearch kind", "", ".go", func(v id) ui.Element {
		return FileSearch("L", twoFiles, none(), v, none(), FileSearchOptions{})
	})
	outside(t, "NewFolder", "", "a/b", func(v id) ui.Element { return NewFolder(v, func(string) {}, NewFolderOptions{}) })
	outside(t, "RenameRow", "a.txt", "b.go", func(v id) ui.Element { return RenameRow(v) })
}

func TestOtherValuesFollow(t *testing.T) {
	type set = *ui.Signal[[]string]
	type flag = *ui.Signal[bool]
	outside(t, "FileList sort", SortName, SortSize, func(v *ui.Signal[FileSort]) ui.Element {
		return FileList("L", twoFiles, none(), v, FileListOptions{})
	})
	outside(t, "Permissions", Viewer, Owner, func(v *ui.Signal[PermissionRole]) ui.Element {
		return Permissions("L", v, PermissionsOptions{})
	})
	outside(t, "Conflict", ConflictNone, KeepMine, func(v *ui.Signal[ConflictChoice]) ui.Element {
		return Conflict("L", twoFiles[0], twoFiles[1], v, ConflictOptions{})
	})
	outside(t, "PathBar", 0, 1, func(v *ui.Signal[int]) ui.Element { return PathBar("L", []string{"a", "b"}, v) })
	outside(t, "FileCrumbs", 0, 1, func(v *ui.Signal[int]) ui.Element {
		return FileCrumbs("L", []string{"a", "b"}, v, FileCrumbsOptions{})
	})
	outside(t, "Thumbs zoom", 1.0, 2.0, func(v *ui.Signal[float64]) ui.Element {
		return Thumbs("L", twoFiles, v, none(), ThumbsOptions{})
	})
	outside(t, "FileTags", nil, []string{"b"}, func(v set) ui.Element { return FileTags("L", []string{"a", "b"}, v) })
	outside(t, "Starred", nil, []string{"a"}, func(v set) ui.Element { return Starred("L", twoFiles, v, StarredOptions{}) })
	outside(t, "Dropzone", nil, []string{"/a"}, func(v set) ui.Element { return Dropzone("L", v, DropzoneOptions{}) })
	outside(t, "ColumnBrowser", []string{"", ""}, []string{"Marketing", "Reports"}, func(v set) ui.Element {
		return ColumnBrowser("L", twoCols, v)
	})
	outside(t, "FolderCard", false, true, func(v flag) ui.Element { return FolderCard("L", 2, v, FolderCardOptions{}) })
	outside(t, "QuotaWarning", false, true, func(v flag) ui.Element {
		return QuotaWarning(bytesOf(90), bytesOf(100), v, QuotaWarningOptions{})
	})
	outside(t, "UploadList", []UploadItem{{"a", "a.go", 100, 0.2}}, []UploadItem{{"a", "a.go", 100, 1}}, func(v *ui.Signal[[]UploadItem]) ui.Element {
		return UploadList("L", v, UploadListOptions{})
	})
	outside(t, "Storage", []StoragePart{{"a", "A", 10}}, []StoragePart{{"a", "A", 30}, {"b", "B", 20}}, func(v *ui.Signal[[]StoragePart]) ui.Element {
		return Storage("L", v, bytesOf(100), StorageOptions{})
	})
}

// Each user edit runs OnChange once.
func TestEditsReportOnce(t *testing.T) {
	for _, it := range []struct {
		name, press string
		view        func() ui.Element
	}{
		{"FileGrid", "a.go", func() ui.Element { return FileGrid("L", twoFiles, none(), FileGridOptions{}) }},
		{"FileSearch", "a.go", func() ui.Element { return FileSearch("L", twoFiles, none(), none(), none(), FileSearchOptions{}) }},
		{"ImageFiles", "a.go", func() ui.Element { return ImageFiles("L", sampleImages(), none()) }},
		{"RecentFiles", "a.go", func() ui.Element { return RecentFiles("L", twoFiles, none(), RecentFilesOptions{}) }},
		{"ZipList", "a.go", func() ui.Element { return ZipList("L", twoZips, none(), ZipListOptions{}) }},
		{"FileTypeFilter", "Go 1", func() ui.Element { return FileTypeFilter("L", twoTypes, none()) }},
		{"FileTags", "b", func() ui.Element { return FileTags("L", []string{"a", "b"}, listed[string]()) }},
		{"Starred", "Star a.go", func() ui.Element { return Starred("L", twoFiles, listed[string](), StarredOptions{}) }},
		{"ColumnBrowser", "Marketing", func() ui.Element { return ColumnBrowser("L", twoCols, listed("", "")) }},
		{"PathBar", "b", func() ui.Element { return PathBar("L", []string{"a", "b"}, ui.NewSignal(0)) }},
		{"Permissions", "Owner", func() ui.Element { return Permissions("L", ui.NewSignal(Viewer), PermissionsOptions{}) }},
		{"Conflict", "Keep both", func() ui.Element {
			return Conflict("L", twoFiles[0], twoFiles[1], ui.NewSignal(ConflictNone), ConflictOptions{})
		}},
		{"MoveDialog", "Work", func() ui.Element {
			return MoveDialog("L", []string{"Home", "Work"}, none(), func(string) {}, MoveDialogOptions{})
		}},
		{"FolderCard", "Docs", func() ui.Element { return FolderCard("Docs", 2, ui.NewSignal(false), FolderCardOptions{}) }},
		{"QuotaWarning", "Upgrade", func() ui.Element {
			return QuotaWarning(bytesOf(90), bytesOf(100), ui.NewSignal(false), QuotaWarningOptions{})
		}},
	} {
		changed := 0
		tt := open(t, func() { it.view().OnChange(func() { changed++ }) }, 520, 360)
		uitest.Click(t, tt, it.press)
		uitest.Rests(t, tt, it.name)
		if changed != 1 {
			t.Errorf("%s: OnChange ran %d times", it.name, changed)
		}
	}
	changed := 0
	tt := open(t, func() { NewFolder(none(), func(string) {}, NewFolderOptions{}).OnChange(func() { changed++ }) }, 520, 200)
	uitest.Click(t, tt, "Folder name")
	tt.Type("a")
	tt.Frame()
	if changed != 1 {
		t.Errorf("NewFolder: OnChange ran %d times", changed)
	}
}
