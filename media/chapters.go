package media

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	rowBase = s.Of(line, s.Gap(12), s.Padding(8, 12))
	rowOn   = s.Checked(s.Background(s.Palette.Accent.Alpha(0.1)))
)

// Chapter is a titled start point in a clip.
type Chapter struct {
	ID, Title string
	At        time.Duration
}

// ChaptersOptions tune a Chapters.
type ChaptersOptions struct{}

// Chapters lists chapters; picking one moves pos to its start.
func Chapters[V ui.ListValue[Chapter]](label string, chapters V, pos *ui.Signal[time.Duration], o ChaptersOptions) ui.Element {
	bad := fmt.Sprintf("media: Chapters %q needs a label, chapters and a pos not negative", label)
	read, id := kit.List[Chapter](chapters), func(ch Chapter) string { return ch.ID }
	if label == "" || read == nil || len(ui.Untrack(read)) == 0 || pos == nil {
		panic(bad)
	}
	needs(func() bool { return pos.Get() >= 0 }, bad)
	all := listed("Chapters", label, read, id, func(now []Chapter) {
		for i, ch := range now {
			if ch.Title == "" || ch.At < 0 || (i > 0 && ch.At <= now[i-1].At) {
				panic(fmt.Sprintf("media: Chapters %q chapters need titles and rising starts", label))
			}
		}
	})
	now := ui.NewMemo(func() string {
		in := ""
		for _, ch := range all() {
			if pos.Get() >= ch.At {
				in = ch.ID
			}
		}
		return in
	})
	root := group(ui.Column(), label).BaseStyle(s.Gap(2)).Style(wide).FocusGroup(ui.Vertical)
	return root.Children(func() {
		ui.For(all, id, func(ch Chapter) {
			on := func() bool { return now.Get() == ch.ID }
			index := func() int { return place(all(), id, ch.ID) }
			row(ch.Title, on, ui.Untrack(index)).OnClick(func() {
				if pos.Peek() == ch.At {
					return
				}
				pos.Set(ch.At)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("Chapters", "jumped", "index", index())
			}).Children(func() {
				kit.Numeric(clock(ch.At)).BaseStyle(s.Width(48)).Style(quiet, s.NoShrink(true))
				ui.Text(ch.Title).Style(single, s.Grow(1), snappy, s.When(on, s.TextColor(s.Palette.Accent)))
			})
		})
	})
}

// row is a list button, tinted while on.
func row(name string, on func() bool, i int) ui.Element {
	r := kit.Press(ui.ButtonBase().BaseStyle(rowBase).Label(name).Checked(on)).Style(wide, s.Radius(kit.Radius(1)), hoverable, rowOn)
	return kit.Arrive(r, kit.From{Fade: 1, Y: 6}, time.Duration(i)*30*time.Millisecond)
}
