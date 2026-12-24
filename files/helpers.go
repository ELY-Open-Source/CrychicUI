// Package files holds file management components.
package files

import (
	"fmt"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileItem describes one file or folder.
type FileItem struct {
	// ID stays the same for the life of a file.
	ID, Name string
	Size     int64
	Modified time.Time
	Dir      bool
	// Path is the folder holding it, when shown.
	Path string
}

func fileID(f FileItem) string { return f.ID }

func same(v string) string { return v }

func def(v *string, d string) {
	if *v == "" {
		*v = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

// fixed gives a plain value to what follows one.
func fixed[T any](v T) func() T { return func() T { return v } }

// words reads any text value.
func words[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	return fixed(reflect.ValueOf(v).String())
}

// number reads any number value.
func number[V ui.FloatValue](v V) func() float64 {
	switch x := any(v).(type) {
	case func() float64:
		return x
	case ui.Reader[float64]:
		return x.Get
	}
	r := reflect.ValueOf(v)
	if r.CanInt() {
		return fixed(float64(r.Int()))
	}
	return fixed(r.Float())
}

// tileSide follows a caller's size, else n units of spacing.
func tileSide(component string, v float32, d func() float32) func() float32 {
	if v < 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		panic(fmt.Sprintf("files: %s size must be finite and nonnegative", component))
	}
	if v == 0 {
		return d
	}
	return fixed(v)
}

func validFile(component string, f FileItem) {
	if f.Name == "" || f.Size < 0 {
		panic(fmt.Sprintf("files: %s needs a name and nonnegative size", component))
	}
}

func glyph(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".txt", ".md", ".json", ".log", ".pdf", ".doc", ".docx":
		return "file-text"
	case ".csv", ".xlsx", ".numbers":
		return "file-spreadsheet"
	case ".go", ".js", ".ts", ".css", ".html":
		return "file-code"
	case ".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp":
		return "image"
	case ".zip", ".tar", ".gz":
		return "file-archive"
	case ".mp3", ".wav":
		return "file-audio"
	case ".mp4", ".mov":
		return "file-video"
	default:
		return "file"
	}
}

func itemGlyph(f FileItem) string {
	if f.Dir {
		return "folder"
	}
	return glyph(f.Name)
}

// kindInk is the theme color of a file's kind.
func kindInk(f FileItem) s.Color {
	switch itemGlyph(f) {
	case "folder", "file-archive":
		return s.Palette.Warning
	case "file-code":
		return s.Palette.Accent
	case "image", "file-spreadsheet":
		return s.Palette.Success
	case "file-audio", "file-video":
		return s.Palette.Danger
	}
	if strings.EqualFold(filepath.Ext(f.Name), ".pdf") {
		return s.Palette.Danger
	}
	return s.Palette.TextMuted
}

// inks color parts and tags in turn.
var inks = []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger, s.Palette.TextMuted}

// shortDate is the default date format of file rows.
func shortDate(t time.Time) string { return t.Format("Jan 2, 2006") }

// fileKey is a file's folder and name.
func fileKey(f FileItem) string { return fmt.Sprintf("%q %q", f.Path, f.Name) }

// unique panics when two files share a folder and name.
func unique(component, label string, list []FileItem) {
	seen := map[string]bool{}
	for _, f := range list {
		if seen[fileKey(f)] {
			panic(fmt.Sprintf("files: %s %q has two files named %q in %q", component, label, f.Name, f.Path))
		}
		seen[fileKey(f)] = true
	}
}
