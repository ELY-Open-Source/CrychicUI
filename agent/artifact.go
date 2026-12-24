package agent

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ArtifactKind picks an artifact's glyph.
type ArtifactKind uint8

// Artifact kinds.
const (
	Document ArtifactKind = iota
	Code
	Image
	Sheet
	Web
)

var artifactGlyphs = [...]string{"file-text", "file-code", "file-image", "file-spreadsheet", "globe"}

// ArtifactOptions name the open button.
type ArtifactOptions struct {
	Open string
}

var (
	previewBase = s.Of(centered, s.Height(80))
	previewLook = s.Of(filled, s.Background(s.Palette.Accent.Alpha(0.06)))
	footBase    = s.Of(across, s.Gap(12), s.Padding(12))
	footLook    = s.Of(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	openBase    = s.Of(across, s.Justify(s.Center), s.NoShrink(true), s.Gap(4), s.Padding(6, 12))
)

// Artifact is a card of a generated file with open.
func Artifact(name string, kind ArtifactKind, meta string, onOpen func(), o ArtifactOptions) ui.Element {
	if name == "" || kind > Web {
		panic(fmt.Sprintf("agent: Artifact %q needs a name and a known kind", name))
	}
	need(fmt.Sprintf("Artifact %q", name), "onOpen", onOpen)
	def(&o.Open, "Open")
	root := kit.Lift(kit.Card().Style(filled, s.Overflow(s.Clip))).Role(ui.RoleGroup).Label(name).Group()
	return root.Children(func() {
		ui.Box().BaseStyle(previewBase).Style(previewLook).Children(func() {
			ui.Icon(icon.Must(artifactGlyphs[kind])).Style(s.Size(kit.Space(10)), accent, s.GroupHover(s.Scale(1.08)), snappy)
		})
		ui.Row().BaseStyle(footBase).Style(footLook).Children(func() {
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				ui.Text(name).Style(bold, oneLine)
				if meta != "" {
					note(meta, 0.8).Style(oneLine)
				}
			})
			b := kit.Press(ui.ButtonBase().BaseStyle(openBase).Style(solid, rounded()).Label(o.Open))
			kit.OnClick(b, sound.Open, func() {
				kit.Log("Artifact", "opened", "kind", kind)
				onOpen()
			}).Children(func() {
				ui.Text(o.Open).Style(bold, kept)
				glyph("arrow-up-right")
			})
		})
	})
}
