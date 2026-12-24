package files

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileIconOptions size a FileIcon.
type FileIconOptions struct {
	// Size is the tile's side; zero gives the default.
	Size float32
}

// FileIcon is a tile picked by extension; it swaps.
func FileIcon[N ui.StringValue](name N, o FileIconOptions) ui.Element {
	bad := fmt.Sprintf("files: FileIcon needs a name, got %q", "")
	if kit.IsNil(name) {
		panic(bad)
	}
	read := checked(words(name), func(v string) bool { return v != "" }, bad)
	side := tileSide("FileIcon", o.Size, kit.Space(12))
	file := func() FileItem { return FileItem{Name: read.Get()} }
	ext := func() string { return strings.ToUpper(strings.TrimPrefix(filepath.Ext(read.Get()), ".")) }
	ink := func() s.Color { return kindInk(file()) }
	root := ui.Column().BaseStyle(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(4)).Role(ui.RoleImage).Label(read)
	return root.Children(func() {
		fileTile(file, side)
		ui.Show(func() bool { return ext() != "" }, func() {
			text(ext, 0.6, bold, whole, round, s.TextColor(ink), s.Background(func() s.Color { return ink().Alpha(0.12) })).
				BaseStyle(s.Padding(0, 6)).ContentTransition(ui.ContentTransition{})
		})
	})
}
