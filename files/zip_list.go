package files

import (
	"fmt"
	"math"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ZipEntry is one archived file and its compressed size.
type ZipEntry struct {
	// ID stays the same for the life of an entry.
	ID, Name         string
	Size, Compressed int64
}

// ZipListOptions word an entry's details.
type ZipListOptions struct {
	Compressed, Original string
}

var zipOpen = s.Of(s.Background(s.Palette.Accent.Alpha(0.1)), s.Hover(s.Background(s.Palette.Accent.Alpha(0.1))))

// ZipList lists archive entries; one opens its sizes; cue Toggle.
func ZipList[V ui.ListValue[ZipEntry]](label string, entries V, opened *ui.Signal[string], o ZipListOptions) ui.Element {
	bad := fmt.Sprintf("files: ZipList %q needs entries and an open index or -1", label)
	all := follow("ZipList", label, bad, entries, func(e ZipEntry) string { return e.ID }, func(now []ZipEntry) { validEntries(label, now) })
	oneOf(all, opened, bad)
	def(&o.Compressed, "Compressed")
	def(&o.Original, "Original")
	sums := func() (total, packed int64) {
		for _, e := range all.Get().at {
			total, packed = total+e.Size, packed+e.Compressed
		}
		return total, packed
	}
	root, stagger := card().Role(ui.RoleList).Label(label), kit.Stagger()
	return root.Children(func() {
		kit.CardHead("archive", label, func() {
			sizeText(func() int64 { _, packed := sums(); return packed }, 0.75)
			kit.Chip(func() string { return ratio(sums()) }, s.Palette.Success)
		})
		ui.Column().BaseStyle(s.Padding(4)).Style(filled).Children(func() {
			rows(all, func(id string, now *ui.Memo[ZipEntry]) {
				on, name := is(opened, id), func() string { return now.Get().Name }
				stagger(ui.Column().Style(filled)).Children(func() {
					row := ui.ButtonBase().Label(name).Expanded(on).BaseStyle(line, s.Gap(8), s.Padding(5, 8)).
						Style(rowLook, s.Radius(kit.Radius(1)), s.When(on, zipOpen))
					kit.Press(row).OnClick(func() {
						next := id
						if opened.Peek() == id {
							next = ""
						}
						opened.Set(next)
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("ZipList", "toggled", "index", all.Peek().place(next))
					}).Children(func() {
						mark("chevron-right", 14, snappy, s.TextColor(s.Palette.TextMuted), s.When(on, s.Rotate(90)))
						fileTile(func() FileItem { return FileItem{Name: name()} }, kit.Space(6))
						text(name, 0.85, grown, single)
						sizeText(func() int64 { return now.Get().Size }, 0.8)
					})
					layout.Collapse(on, func() { zipSizes(now, o) })
				})
			})
		})
	})
}

// zipSizes compares an entry's two sizes as bars.
func zipSizes(now *ui.Memo[ZipEntry], o ZipListOptions) {
	ui.Column().BaseStyle(s.Gap(6), s.Padding(6, 12, 8, 48)).Style(filled).Children(func() {
		detail := func(name string, bytes func() int64, share func() float64, ink s.Color) {
			ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
				muted(name, 0.75, whole).BaseStyle(s.Width(80))
				ui.Box().Style(s.Grow(1)).Children(func() { progressBar(fixed(name), share, fixed(ink)) })
				sizeText(bytes, 0.75, whole).BaseStyle(s.Width(56))
			})
		}
		detail(o.Original, func() int64 { return now.Get().Size }, fixed(1.0), s.Palette.Border)
		detail(o.Compressed, func() int64 { return now.Get().Compressed }, func() float64 {
			e := now.Get()
			if e.Size == 0 {
				return 0
			}
			return min(1, float64(e.Compressed)/float64(e.Size))
		}, s.Palette.Success)
	})
}

func validEntries(label string, entries []ZipEntry) {
	var total, packed int64
	seen := map[string]bool{}
	for _, e := range entries {
		if e.Name == "" || seen[e.Name] || e.Size < 0 || e.Compressed < 0 {
			panic(fmt.Sprintf("files: ZipList %q needs unique named entries with sizes", label))
		}
		if e.Size > math.MaxInt64-total || e.Compressed > math.MaxInt64-packed {
			panic(fmt.Sprintf("files: ZipList %q totals exceed int64", label))
		}
		seen[e.Name] = true
		total, packed = total+e.Size, packed+e.Compressed
	}
}

// ratio words how much packed shrank, as "−62%".
func ratio(total, packed int64) string {
	if total <= 0 || packed >= total {
		return "0%"
	}
	return "−" + strconv.Itoa(int(100*(1-float64(packed)/float64(total))+0.5)) + "%"
}
