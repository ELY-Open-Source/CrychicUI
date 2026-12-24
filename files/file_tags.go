package files

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var tagLook = s.Of(round, s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	s.Hover(s.Background(s.Palette.SurfaceHover)))

// chosenInk tints a pill in ink while on.
func chosenInk(on func() bool, ink func() s.Color, fill float32) s.Attr {
	return s.Dynamic(func() s.Attr {
		if !on() {
			return s.Of()
		}
		faint := s.Background(ink().Alpha(fill))
		return s.Of(faint, s.Hover(faint), s.BorderColor(ink()))
	})
}

// subset panics with text unless picked holds distinct listed IDs.
func subset[T any](all *ui.Memo[table[T]], picked *ui.Signal[[]string], text string) {
	if picked == nil {
		panic(text)
	}
	needs(func() bool {
		now := picked.Get()
		for i, id := range now {
			if all.Get().place(id) < 0 || slices.Contains(now[:i], id) {
				return false
			}
		}
		return true
	}, text)
}

// flip has clicks on e add or remove id.
func flip(root, e ui.Element, picked *ui.Signal[[]string], id string, log func(on bool)) ui.Element {
	return e.OnClick(func() {
		next := slices.Clone(picked.Peek())
		i := slices.Index(next, id)
		if i >= 0 {
			next = slices.Delete(next, i, i+1)
		} else {
			next = append(next, id)
		}
		picked.Set(next)
		root.SetChanged()
		sound.Play(sound.Toggle)
		log(i < 0)
	})
}

// FileTags toggles colored file tags, checked when on; cue Toggle.
func FileTags[V ui.ListValue[string]](label string, tags V, selected *ui.Signal[[]string]) ui.Element {
	bad := fmt.Sprintf("files: FileTags %q needs tags and one flag each", label)
	read := kit.List[string](tags)
	if read == nil {
		panic(bad)
	}
	all := follow("FileTags", label, bad, func() []string {
		now := read()
		for i, tag := range now {
			if tag == "" || slices.Contains(now[:i], tag) {
				panic(fmt.Sprintf("files: FileTags %q needs unique tags", label))
			}
		}
		return now
	}, same, func([]string) {})
	subset(all, selected, bad)
	root, stagger := ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(6)).Style(filled).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label), kit.Stagger()
	return root.Children(func() {
		ui.For(func() []string { return all.Get().ids }, same, func(tag string) {
			ink := partInk(all, tag)
			on := func() bool { return slices.Contains(selected.Get(), tag) }
			b := ui.ButtonBase().Label(tag).Tooltip(tag).Checked(on).BaseStyle(line, s.Gap(6), s.Padding(4, 10, 4, 8)).Style(tagLook, chosenInk(on, ink, 0.14))
			flip(root, b, selected, tag, func(on bool) {
				kit.Log("FileTags", "toggled", "index", all.Peek().place(tag), "selected", on)
			})
			stagger(kit.Press(b)).Children(func() {
				k := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
				ui.Box().BaseStyle(s.Direction(s.Stacked), s.Align(s.Center), s.Justify(s.Center), s.Size(14, 14)).Style(whole).Children(func() {
					ui.Box().BaseStyle(s.Size(10, 10)).Style(round, s.Background(ink), s.Scale(func() float32 { return 1 - k.Get() }))
					mark("check", 14, s.TextColor(ink), s.Scale(k.Get), s.Opacity(func() float32 { return min(1, k.Get()) }))
				})
				text(tag, 0.8, bold, whole, single).BaseStyle(s.MaxWidth(160))
			})
		})
	})
}
