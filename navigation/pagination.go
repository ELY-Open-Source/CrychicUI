package navigation

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaginationOptions tune a Pagination.
type PaginationOptions struct {
	// Prev, Next name arrows; Page names a page.
	Prev, Next, Page string
}

var (
	pageBase = s.Of(center, s.Size(36, 36))
	pageLook = s.Of(clear, s.TextColor(s.Palette.Text), s.Hover(lit),
		s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
	gapBase = s.Of(s.Width(24), s.TextAlign(s.Center), s.NoShrink(true))
)

// paged checks a label and a page within pages.
func paged(component, label string, page *ui.Signal[int], pages int) {
	bad := fmt.Sprintf("navigation: %s %q needs a page from 1 to %d", component, label, pages)
	if label == "" || page == nil || pages < 1 {
		panic(bad)
	}
	needs(func() bool { return page.Get() >= 1 && page.Get() <= pages }, bad)
}

// Pagination lists pages with gaps; the current pops.
func Pagination(label string, page *ui.Signal[int], pages int, o PaginationOptions) ui.Element {
	paged("Pagination", label, page, pages)
	def(&o.Prev, "Previous")
	def(&o.Next, "Next")
	def(&o.Page, "Page %d")
	root := ui.Row().BaseStyle(across, s.Gap(4)).Style(start).FocusGroup(ui.Horizontal).Label(label)
	to := func(p int) {
		if p == page.Peek() {
			return
		}
		page.Set(p)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Pagination", "paged", "page", p)
	}
	return root.Children(func() {
		pageArrow(o.Prev, "chevron-left", func() bool { return page.Get() == 1 }, func() { to(page.Peek() - 1) })
		// A gap's key is its place, below zero.
		ui.For(func() []int {
			out := slots(page.Get(), pages)
			for n, p := range out {
				if p == 0 {
					out[n] = -n
				}
			}
			return out
		}, func(p int) int { return p }, func(p int) {
			if p < 0 {
				ui.Text("…").BaseStyle(gapBase).Style(muted)
				return
			}
			on := func() bool { return page.Get() == p }
			pageButton(fmt.Sprintf(o.Page, p)).Checked(on).Style(popping(on)).OnClick(func() { to(p) }).
				Children(func() { kit.Numeric(strconv.Itoa(p)) })
		})
		pageArrow(o.Next, "chevron-right", func() bool { return page.Get() == pages }, func() { to(page.Peek() + 1) })
	})
}

// pageButton is a square page or arrow button.
func pageButton(name string) ui.Element {
	return kit.Press(ui.ButtonBase().Label(name).BaseStyle(pageBase).Style(pageLook, s.Radius(kit.Radius(1))))
}

// pageArrow is a pageButton stepping one page.
func pageArrow(name, face string, off func() bool, onClick func()) {
	pageButton(name).Disabled(off).OnClick(onClick).Children(func() { glyph(face) })
}

// slots lists pages around page; 0 is a gap.
func slots(page, pages int) []int {
	keep := []int{1, pages, page - 1, page, page + 1}
	if page <= 4 {
		keep = append(keep, 2, 3, 4, 5)
	}
	if page >= pages-3 {
		keep = append(keep, pages-4, pages-3, pages-2, pages-1)
	}
	if pages <= 7 {
		keep = keep[:0]
		for p := 1; p <= pages; p++ {
			keep = append(keep, p)
		}
	}
	slices.Sort(keep)
	var out []int
	for _, p := range slices.Compact(keep) {
		if p < 1 || p > pages {
			continue
		}
		if len(out) > 0 && p > out[len(out)-1]+1 {
			out = append(out, 0)
		}
		out = append(out, p)
	}
	return out
}

// popping springs from small whenever on turns true.
func popping(on func() bool) s.Attr {
	k, born := ui.NewAnimated(1, ui.Animation{}), true
	ui.Watch(on, func(now, _ bool) {
		if now && !born {
			k.Jump(0.8)
			k.Play([]ui.Keyframe{{Value: 0.8}, {At: 260 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		}
		born = false
	})
	return ui.LivePose(ui.AnimatedPose{Scale: k})
}
