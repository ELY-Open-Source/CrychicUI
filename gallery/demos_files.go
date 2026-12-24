package gallery

import (
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/files"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var filesEntries = []Entry{
	{ID: 941, Name: "FileList", Category: "files", Summary: "Rows with icon, name, size, date; sort; cue Select.", Demo: demoFileList},
	{ID: 942, Name: "FileGrid", Category: "files", Summary: "Icon tiles with names; cue Select.", Demo: demoFileGrid},
	{ID: 943, Name: "FileIcon", Category: "files", Summary: "Tile chosen by extension; swaps.", Demo: demoFileIcon},
	{ID: 944, Name: "Dropzone", Category: "files", Summary: "Area for dropped files; border animates; cue Drop.", Demo: demoDropzone},
	{ID: 945, Name: "UploadList", Category: "files", Summary: "Files with bars and cancel; cue Close.", Demo: demoUploadList},
	{ID: 946, Name: "FilePreview", Category: "files", Summary: "Text, image or info preview by type.", Demo: demoFilePreview},
	{ID: 947, Name: "FileCard", Category: "files", Summary: "Preview band, name, size and menu; lifts.", Demo: demoFileCard},
	{ID: 948, Name: "FolderCard", Category: "files", Summary: "Folder with item count; opens; cue Open.", Demo: demoFolderCard},
	{ID: 949, Name: "PathBar", Category: "files", Summary: "Folders of a path; cue Tap.", Demo: demoPathBar},
	{ID: 950, Name: "NewFolder", Category: "files", Summary: "Inline row naming a new folder; cue Pop.", Demo: demoNewFolder},
	{ID: 951, Name: "RenameRow", Category: "files", Summary: "Name edited in place; cue Success.", Demo: demoRenameRow},
	{ID: 952, Name: "MoveDialog", Category: "files", Summary: "Folder tree choosing a target; cue Drop.", Demo: demoMoveDialog},
	{ID: 953, Name: "ShareDialog", Category: "files", Summary: "People with roles and a link; cue Pop.", Demo: demoShareDialog},
	{ID: 954, Name: "Permissions", Category: "files", Summary: "Owner, editor, viewer rows; cue Select.", Demo: demoPermissions},
	{ID: 955, Name: "Trash", Category: "files", Summary: "Deleted items with restore; cue Success.", Demo: demoTrash},
	{ID: 956, Name: "Properties", Category: "files", Summary: "Size, type, dates, path.", Demo: demoProperties},
	{ID: 957, Name: "Versions", Category: "files", Summary: "File versions with restore; cue Success.", Demo: demoVersions},
	{ID: 958, Name: "RecentFiles", Category: "files", Summary: "Recently opened rows; cue Tap.", Demo: demoRecentFiles},
}

func init() { register(filesEntries...) }

// fileDay is a fixed demo time before Oct 24, 2026.
func fileDay(daysAgo int, hour int) time.Time {
	return time.Date(2026, 10, 24-daysAgo, 9+hour, 15, 0, 0, time.UTC)
}

// fileColumn lays a files demo out width wide.
func fileColumn(width float32, view func()) {
	ui.Column().Style(s.Width(width), s.Gap(8)).Children(view)
}

func demoFileItems() []files.FileItem {
	return []files.FileItem{
		{ID: "receipts", Name: "Receipts", Dir: true, Modified: fileDay(3, 0)},
		{ID: "report", Name: "Q3 board report.pdf", Size: 2_480_000, Modified: fileDay(0, 1)},
		{ID: "revenue", Name: "revenue-by-region.xlsx", Size: 184_000, Modified: fileDay(1, 4)},
		{ID: "notes", Name: "launch-notes.md", Size: 6_200, Modified: fileDay(0, 0)},
		{ID: "floorplan", Name: "office-floorplan.png", Size: 1_120_000, Modified: fileDay(6, 2)},
		{ID: "billing", Name: "billing.go", Size: 14_800, Modified: fileDay(2, 3)},
	}
}

// filePlace is where a file with id is in list.
func filePlace(list []files.FileItem, id string) int {
	return slices.IndexFunc(list, func(f files.FileItem) bool { return f.ID == id })
}

func demoFileList(log func(string)) {
	list, selected, sort := demoFileItems(), ui.NewSignal(""), ui.NewSignal(files.SortName)
	fileColumn(520, func() {
		before := sort.Peek()
		files.FileList("Documents", list, selected, sort, files.FileListOptions{}).OnChange(func() {
			if sort.Peek() != before {
				before = sort.Peek()
				log(fmt.Sprintf("sort %d", before))
				return
			}
			log("selected " + list[filePlace(list, selected.Peek())].Name)
		})
	})
}

func demoFileGrid(log func(string)) {
	list, selected := demoFileItems(), ui.NewSignal("")
	fileColumn(480, func() {
		files.FileGrid("Documents", list, selected, files.FileGridOptions{}).OnChange(func() {
			log("selected " + list[filePlace(list, selected.Peek())].Name)
		})
	})
}

func demoFileIcon(log func(string)) {
	ui.Row().Style(s.Width(480), s.Gap(16)).Children(func() {
		for _, name := range []string{"report.pdf", "billing.go", "sales.xlsx", "photo.png", "notes.md", "backup.zip"} {
			files.FileIcon(name, files.FileIconOptions{})
		}
	})
}

func demoDropzone(log func(string)) {
	paths := ui.NewSignalFunc([]string{"/Users/ana/Desktop/Q3 board report.pdf"}, nil)
	fileColumn(480, func() {
		files.Dropzone("Upload to Documents", paths, files.DropzoneOptions{}).OnChange(func() {
			log(fmt.Sprintf("%d paths", len(paths.Peek())))
		})
	})
}

func demoUploadList(log func(string)) {
	uploads := ui.NewSignalFunc([]files.UploadItem{
		{ID: "report", Name: "Q3 board report.pdf", Size: 2_480_000, Progress: 1},
		{ID: "floorplan", Name: "office-floorplan.png", Size: 1_120_000, Progress: 0.64},
		{ID: "revenue", Name: "revenue-by-region.xlsx", Size: 184_000, Progress: 0.22},
	}, nil)
	fileColumn(480, func() {
		files.UploadList("Uploading to Documents", uploads, files.UploadListOptions{}).OnChange(func() {
			log(fmt.Sprintf("%d uploads left", len(uploads.Peek())))
		})
	})
}

const launchNotes = `# Launch notes

- Billing moves to monthly invoices on Nov 1.
- EU workspaces get VAT on every line.
- Support answers in English and German.

Owner: Ana Reyes
`

func demoFilePreview(log func(string)) {
	fileColumn(480, func() {
		files.FilePreview("Preview", files.FileItem{Name: "launch-notes.md", Size: 6_200, Modified: fileDay(0, 0)}, launchNotes, nil,
			files.FilePreviewOptions{Height: 170})
	})
}

func demoFileCard(log func(string)) {
	ui.Row().Style(s.Width(480), s.Gap(12)).Children(func() {
		for _, f := range demoFileItems()[1:3] {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				files.FileCard(f, func(a files.FileAction) { log(fmt.Sprintf("action %d on %s", a, f.Name)) }, files.FileCardOptions{})
			})
		}
	})
}

func demoFolderCard(log func(string)) {
	opened := ui.NewSignal(false)
	fileColumn(360, func() {
		files.FolderCard("Receipts", 48, opened, files.FolderCardOptions{}).OnChange(func() { log("opened Receipts") })
	})
}

func demoPathBar(log func(string)) {
	parts, at := []string{"Acme", "Finance", "Reports", "2026", "Q3"}, ui.NewSignal(4)
	fileColumn(480, func() {
		files.PathBar("Path", parts, at).OnChange(func() { log("at " + parts[at.Peek()]) })
	})
}

func demoNewFolder(log func(string)) {
	name := ui.NewSignal("")
	fileColumn(420, func() {
		files.NewFolder(name, func(made string) {
			log(fmt.Sprintf("created %d runes", utf8.RuneCountInString(made)))
		}, files.NewFolderOptions{}).OnChange(func() {
			log(fmt.Sprintf("typed %d runes", utf8.RuneCountInString(name.Peek())))
		})
	})
}

func demoRenameRow(log func(string)) {
	name := ui.NewSignal("draft.md")
	fileColumn(420, func() {
		files.RenameRow(name).OnChange(func() { log(fmt.Sprintf("renamed %d runes", utf8.RuneCountInString(name.Peek()))) })
	})
}

func demoMoveDialog(log func(string)) {
	folders := []string{"Acme", "Acme/Finance", "Acme/Finance/Reports", "Acme/Finance/Receipts", "Acme/Marketing", "Acme/Marketing/Launch"}
	target := ui.NewSignal("")
	fileColumn(420, func() {
		files.MoveDialog("Move Q3 board report.pdf", folders, target, func(folder string) { log("moved to " + folder) }, files.MoveDialogOptions{}).
			OnChange(func() { log("target " + target.Peek()) })
	})
}

func demoShareDialog(log func(string)) {
	people := []files.SharePerson{
		{ID: "ana", Name: "Ana Reyes", Email: "ana@acme.dev", Role: "Owner"},
		{ID: "kai", Name: "Kai Mori", Email: "kai@acme.dev", Role: "Editor"},
		{ID: "lena", Name: "Lena Fischer", Email: "lena@acme.dev", Role: "Viewer"},
	}
	fileColumn(440, func() {
		files.ShareDialog("Share Q3 board report", people, "https://drive.acme.dev/s/q3-board-7f2c",
			files.ShareDialogOptions{OnCopy: func() { log("copied link") }})
	})
}

func demoPermissions(log func(string)) {
	role := ui.NewSignal(files.Viewer)
	fileColumn(420, func() {
		files.Permissions("Access for Lena Fischer", role, files.PermissionsOptions{}).OnChange(func() {
			log(fmt.Sprintf("role %d", role.Peek()))
		})
	})
}

func demoTrash(log func(string)) {
	items := ui.NewSignalFunc([]files.FileItem{
		{ID: "pricing", Name: "old-pricing.xlsx", Size: 96_000, Modified: fileDay(2, 0), Path: "Finance"},
		{ID: "logo", Name: "logo-draft-3.png", Size: 640_000, Modified: fileDay(5, 1), Path: "Marketing/Launch"},
		{ID: "minutes", Name: "meeting-notes-sept.md", Size: 3_100, Modified: fileDay(12, 0), Path: "Acme"},
	}, nil)
	fileColumn(480, func() {
		files.Trash("Trash", items, func(id string) {
			i := filePlace(items.Peek(), id)
			name := items.Peek()[i].Name
			items.Set(slices.Delete(slices.Clone(items.Peek()), i, i+1))
			log("restored " + name)
		}, files.TrashOptions{})
	})
}

func demoProperties(log func(string)) {
	fileColumn(440, func() {
		files.Properties(files.FileItem{Name: "Q3 board report.pdf", Size: 2_480_000, Modified: fileDay(0, 1)},
			"/Acme/Finance/Reports/2026/Q3 board report.pdf", "PDF document", fileDay(9, 0), files.PropertiesOptions{})
	})
}

func demoVersions(log func(string)) {
	versions := []files.VersionItem{
		{ID: "v4", Author: "Ana Reyes", Modified: fileDay(0, 1), Size: 2_480_000, Current: true},
		{ID: "v3", Author: "Kai Mori", Modified: fileDay(1, 5), Size: 2_410_000},
		{ID: "v2", Author: "Ana Reyes", Modified: fileDay(3, 2), Size: 1_980_000},
		{ID: "v1", Author: "Lena Fischer", Modified: fileDay(9, 0), Size: 860_000},
	}
	fileColumn(480, func() {
		files.Versions("Versions of Q3 board report.pdf", versions, func(id string) { log("restored " + id) }, files.VersionsOptions{})
	})
}

func demoRecentFiles(log func(string)) {
	list := []files.FileItem{
		{ID: "report", Name: "Q3 board report.pdf", Modified: fileDay(0, 1), Path: "Finance/Reports/2026"},
		{ID: "notes", Name: "launch-notes.md", Modified: fileDay(0, 0), Path: "Marketing/Launch"},
		{ID: "revenue", Name: "revenue-by-region.xlsx", Modified: fileDay(1, 4), Path: "Finance"},
		{ID: "billing", Name: "billing.go", Modified: fileDay(2, 3), Path: "Engineering/api"},
	}
	opened := ui.NewSignal("")
	fileColumn(480, func() {
		files.RecentFiles("Recent", list, opened, files.RecentFilesOptions{OnOpen: func(id string) {
			log("opened " + list[filePlace(list, id)].Name)
		}})
	})
}
