package gallery

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/files"
	"github.com/egoist/mygo/ui"
)

var filesEntries2 = []Entry{
	{ID: 959, Name: "Storage", Category: "files", Summary: "Usage by type with a growing bar.", Demo: demoFileStorage},
	{ID: 960, Name: "SyncRow", Category: "files", Summary: "File with sync state icon; spins while syncing.", Demo: demoFileSyncRow},
	{ID: 961, Name: "DownloadRow", Category: "files", Summary: "Name, bar, speed, time left, open; cue Success.", Demo: demoDownloadRow},
	{ID: 962, Name: "ZipList", Category: "files", Summary: "Archive entries with sizes; cue Toggle.", Demo: demoZipList},
	{ID: 963, Name: "ImageFiles", Category: "files", Summary: "Thumbnails with names; cue Select.", Demo: demoImageFiles},
	{ID: 964, Name: "Compress", Category: "files", Summary: "Before and after size as bars.", Demo: demoCompress},
	{ID: 965, Name: "FileSearch", Category: "files", Summary: "Name search with type filters; cue Select.", Demo: demoFileSearch},
	{ID: 966, Name: "ColumnBrowser", Category: "files", Summary: "Finder-style columns; columns slide; cue Select.", Demo: demoColumnBrowser},
	{ID: 967, Name: "FileCrumbs", Category: "files", Summary: "Path crumbs with folder menus; cue Open.", Demo: demoFileCrumbs},
	{ID: 968, Name: "QuotaWarning", Category: "files", Summary: "Near-full banner with upgrade; cue Warning.", Demo: demoQuotaWarning},
	{ID: 969, Name: "Starred", Category: "files", Summary: "Starred files; star toggles; cue Toggle.", Demo: demoStarred},
	{ID: 970, Name: "Conflict", Category: "files", Summary: "Keep mine, keep theirs, keep both; cue Select.", Demo: demoConflict},
	{ID: 971, Name: "SelectBar", Category: "files", Summary: "Selected count with actions; slides; cue Tap.", Demo: demoSelectBar},
	{ID: 972, Name: "FileTags", Category: "files", Summary: "Colored tags on files; cue Toggle.", Demo: demoFileTags},
	{ID: 973, Name: "UploadButtonRow", Category: "files", Summary: "Upload and new menu; cue Open.", Demo: demoUploadButtonRow},
	{ID: 974, Name: "FileTypeFilter", Category: "files", Summary: "Type chips with counts; cue Toggle.", Demo: demoFileTypeFilter},
	{ID: 975, Name: "Thumbs", Category: "files", Summary: "Large icon view with zoom slider; cue Tick.", Demo: demoFileThumbs},
}

func init() { register(filesEntries2...) }

func demoFileStorage(log func(string)) {
	fileColumn(440, func() {
		files.Storage("Acme workspace", []files.StoragePart{
			{ID: "documents", Name: "Documents", Bytes: 21_400_000_000},
			{ID: "images", Name: "Images", Bytes: 14_800_000_000},
			{ID: "video", Name: "Video", Bytes: 9_600_000_000},
			{ID: "archives", Name: "Archives", Bytes: 3_100_000_000},
		}, func() int64 { return 100_000_000_000 }, files.StorageOptions{})
	})
}

func demoFileSyncRow(log func(string)) {
	fileColumn(440, func() {
		for _, row := range []struct {
			item  files.FileItem
			state files.SyncState
		}{
			{files.FileItem{Name: "Q3 board report.pdf", Size: 2_480_000, Path: "Finance/Reports"}, files.Synced},
			{files.FileItem{Name: "office-floorplan.png", Size: 1_120_000, Path: "Facilities"}, files.Syncing},
			{files.FileItem{Name: "payroll-october.xlsx", Size: 310_000, Path: "HR"}, files.SyncFailed},
		} {
			files.SyncRow(row.item, func() files.SyncState { return row.state }, files.SyncRowOptions{})
		}
	})
}

func demoDownloadRow(log func(string)) {
	opened := ui.NewSignal(false)
	fileColumn(440, func() {
		files.DownloadRow(files.FileItem{Name: "customer-export.csv", Size: 48_000_000}, 0.42,
			func() int64 { return 3_200_000 }, opened, files.DownloadRowOptions{})
		files.DownloadRow(files.FileItem{Name: "brand-assets.zip", Size: 126_000_000}, 1,
			func() int64 { return 0 }, opened, files.DownloadRowOptions{}).OnChange(func() { log("opened download") })
	})
}

func demoZipList(log func(string)) {
	opened := ui.NewSignal("")
	entries := []files.ZipEntry{
		{ID: "logo", Name: "logo.svg", Size: 18_400, Compressed: 6_100},
		{ID: "guidelines", Name: "guidelines.pdf", Size: 4_200_000, Compressed: 3_800_000},
		{ID: "palette", Name: "palette.json", Size: 2_300, Compressed: 640},
		{ID: "hero", Name: "launch-hero.png", Size: 2_900_000, Compressed: 2_860_000},
	}
	fileColumn(440, func() {
		files.ZipList("brand-assets.zip", entries, opened, files.ZipListOptions{}).OnChange(func() {
			log(fmt.Sprintf("open %d", slices.IndexFunc(entries, func(e files.ZipEntry) bool { return e.ID == opened.Peek() })))
		})
	})
}

func demoImageFiles(log func(string)) {
	selected, p := ui.NewSignal("harbor"), photos()
	images := []files.ImageFile{
		{Item: files.FileItem{ID: "harbor", Name: "harbor-dawn.jpg", Size: 3_400_000}, Image: p[0]},
		{Item: files.FileItem{ID: "lake", Name: "lake-house.jpg", Size: 2_900_000}, Image: p[1]},
		{Item: files.FileItem{ID: "meadow", Name: "meadow.jpg", Size: 4_100_000}, Image: p[2]},
	}
	fileColumn(480, func() {
		files.ImageFiles("Photos", images, selected).OnChange(func() {
			i := slices.IndexFunc(images, func(it files.ImageFile) bool { return it.Item.ID == selected.Peek() })
			log("selected " + images[i].Item.Name)
		})
	})
}

func demoCompress(log func(string)) {
	fileColumn(440, func() {
		files.Compress("brand-assets.zip", func() int64 { return 7_120_000 }, func() int64 { return 2_650_000 }, files.CompressOptions{})
	})
}

func demoFileSearch(log func(string)) {
	list := []files.FileItem{
		{ID: "q3", Name: "Q3 board report.pdf", Size: 2_480_000, Path: "Finance/Reports"},
		{ID: "revenue", Name: "Q3 revenue.xlsx", Size: 184_000, Path: "Finance"},
		{ID: "notes", Name: "q3-launch-notes.md", Size: 6_200, Path: "Marketing/Launch"},
		{ID: "billing", Name: "billing.go", Size: 14_800, Path: "Engineering/api"},
		{ID: "q2", Name: "Q2 board report.pdf", Size: 2_310_000, Path: "Finance/Reports"},
	}
	query, kind, selected := ui.NewSignal("q3"), ui.NewSignal(""), ui.NewSignal("")
	fileColumn(480, func() {
		kindBefore, queryBefore := kind.Peek(), query.Peek()
		files.FileSearch("Search files", list, query, kind, selected, files.FileSearchOptions{}).OnChange(func() {
			switch {
			case kind.Peek() != kindBefore:
				log("kind " + kind.Peek())
			case query.Peek() != queryBefore:
				log(fmt.Sprintf("query %d chars", utf8.RuneCountInString(query.Peek())))
			default:
				log("selected " + list[filePlace(list, selected.Peek())].Name)
			}
			kindBefore, queryBefore = kind.Peek(), query.Peek()
		})
	})
}

func demoColumnBrowser(log func(string)) {
	columns := [][]string{
		{"Finance", "Marketing", "Engineering"},
		{"Reports", "Receipts", "Payroll"},
		{"Q3 board report.pdf", "Q2 board report.pdf", "Annual 2025.pdf"},
	}
	selected := ui.NewSignalFunc([]string{"Finance", "Reports", ""}, nil)
	fileColumn(520, func() {
		files.ColumnBrowser("Browse Acme", columns, selected).OnChange(func() {
			at := make([]int, len(columns))
			for i, name := range selected.Peek() {
				at[i] = slices.Index(columns[i], name)
			}
			log(fmt.Sprint(at))
		})
	})
}

func demoFileCrumbs(log func(string)) {
	parts, at := []string{"Acme", "Finance", "Reports", "2026"}, ui.NewSignal(3)
	fileColumn(480, func() {
		files.FileCrumbs("Path", parts, at, files.FileCrumbsOptions{}).OnChange(func() { log(fmt.Sprintf("opened %d", at.Peek())) })
	})
}

func demoQuotaWarning(log func(string)) {
	upgraded := ui.NewSignal(false)
	fileColumn(480, func() {
		files.QuotaWarning(func() int64 { return 91_400_000_000 }, func() int64 { return 100_000_000_000 }, upgraded,
			files.QuotaWarningOptions{}).OnChange(func() { log("upgraded") })
	})
}

func demoStarred(log func(string)) {
	list := []files.FileItem{
		{ID: "report", Name: "Q3 board report.pdf", Path: "Finance/Reports"},
		{ID: "guidelines", Name: "brand-guidelines.pdf", Path: "Marketing"},
		{ID: "roadmap", Name: "roadmap-2027.md", Path: "Product"},
		{ID: "floorplan", Name: "office-floorplan.png", Path: "Facilities"},
	}
	starred := ui.NewSignalFunc([]string{"report", "guidelines"}, nil)
	fileColumn(440, func() {
		files.Starred("Starred", list, starred, files.StarredOptions{}).OnChange(func() {
			on := make([]bool, len(list))
			for i, f := range list {
				on[i] = slices.Contains(starred.Peek(), f.ID)
			}
			log(fmt.Sprint(on))
		})
	})
}

func demoConflict(log func(string)) {
	choice := ui.NewSignal(files.ConflictNone)
	mine := files.FileItem{Name: "budget-2027.xlsx", Size: 212_000, Modified: fileDay(0, 1)}
	theirs := files.FileItem{Name: "budget-2027.xlsx", Size: 198_000, Modified: fileDay(0, 0)}
	fileColumn(480, func() {
		files.Conflict("budget-2027.xlsx changed in two places", mine, theirs, choice, files.ConflictOptions{}).
			OnChange(func() { log(fmt.Sprintf("choice %d", choice.Peek())) })
	})
}

func demoSelectBar(log func(string)) {
	fileColumn(480, func() {
		files.SelectBar(3, func(a files.SelectAction) { log(fmt.Sprintf("action %d", a)) }, files.SelectBarOptions{})
	})
}

func demoFileTags(log func(string)) {
	tags := []string{"Invoices", "Urgent", "Contracts", "Q3", "Archive"}
	selected := ui.NewSignalFunc([]string{"Invoices", "Q3"}, nil)
	fileColumn(440, func() {
		files.FileTags("Tags", tags, selected).OnChange(func() {
			on := make([]bool, len(tags))
			for i, tag := range tags {
				on[i] = slices.Contains(selected.Peek(), tag)
			}
			log(fmt.Sprint(on))
		})
	})
}

func demoUploadButtonRow(log func(string)) {
	fileColumn(440, func() {
		files.UploadButtonRow(func(a files.UploadAction) { log(fmt.Sprintf("action %d", a)) }, files.UploadButtonRowOptions{})
	})
}

func demoFileTypeFilter(log func(string)) {
	selected := ui.NewSignal("")
	types := []files.TypeCount{
		{ID: "documents", Kind: "Documents", Sample: "a.pdf", Count: 128},
		{ID: "spreadsheets", Kind: "Spreadsheets", Sample: "a.xlsx", Count: 42},
		{ID: "images", Kind: "Images", Sample: "a.png", Count: 311},
		{ID: "code", Kind: "Code", Sample: "a.go", Count: 57},
		{ID: "archives", Kind: "Archives", Sample: "a.zip", Count: 9},
	}
	fileColumn(480, func() {
		files.FileTypeFilter("File types", types, selected).OnChange(func() {
			log(fmt.Sprintf("selected %d", slices.IndexFunc(types, func(t files.TypeCount) bool { return t.ID == selected.Peek() })))
		})
	})
}

func demoFileThumbs(log func(string)) {
	list, zoom, selected := demoFileItems(), ui.NewSignal(1.0), ui.NewSignal("")
	fileColumn(520, func() {
		files.Thumbs("Documents", list, zoom, selected, files.ThumbsOptions{}).OnChange(func() {
			log(fmt.Sprintf("selected %d zoom %.2f", filePlace(list, selected.Peek()), zoom.Peek()))
		})
	})
}
