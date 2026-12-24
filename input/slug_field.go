package input

import (
	"strings"
	"unicode"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// SlugFieldOptions tune a SlugField.
type SlugFieldOptions struct {
	// Label is caller copy.
	Label string
}

// SlugField derives a slug from a title until locked.
func SlugField[V ui.StringValue](title V, slug *ui.Signal[string], locked *ui.Signal[bool], o SlugFieldOptions) ui.Element {
	if slug == nil || locked == nil {
		panic("input: SlugField needs slug and lock state")
	}
	if kit.IsNil(title) {
		panic("input: SlugField requires non-nil title")
	}
	def(&o.Label, "Slug")
	read := str(title)
	root := stack(4)
	return root.Children(func() {
		name := caption(o.Label)
		ui.Watch(func() string {
			locked.Get() // a fixed title alone would be a static Watch
			return read()
		}, func(now, last string) {
			if now != last && !locked.Peek() {
				slug.Set(slugify(now))
			}
		})
		frame().Children(func() {
			in := bare(slug, o.Label, fieldPad)
			in.LabelledBy(name)
			edited := shaped(in, slug, slugify)
			forwardIf(root, in.Element, func() bool {
				was := locked.Peek()
				locked.Set(true)
				return edited() || !was
			})
			iconButton("Lock "+o.Label, func() *ui.SVG {
				if locked.Get() {
					return icon.Must("lock")
				}
				return icon.Must("lock-open")
			}, 8, sound.Toggle, func() {
				locked.Set(!locked.Peek())
				root.SetChanged()
				kit.Log("SlugField", "locked", "locked", locked.Peek())
			})
		})
	})
}

// slugify writes lower-case words joined by hyphens.
func slugify(s string) string {
	var out strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			out.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			out.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(out.String(), "-")
}
