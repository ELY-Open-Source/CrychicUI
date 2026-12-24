package content

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Heading is an outline entry; Depth is 0 to 2.
type Heading struct {
	ID, Title string
	Depth     int
}

// DocTOCOptions word the outline.
type DocTOCOptions struct{ Title string }

var (
	entryBase = s.Of(across, s.Height(28), s.Padding(0, 8, 0, 0))
	entryLit  = s.Of(filled, kept, snappy, accented)
	entryDim  = s.Of(filled, kept, snappy, muted, s.Hover(s.TextColor(s.Palette.Text)))
)

// DocTOC is a page outline; cue Select.
func DocTOC[V ui.ListValue[Heading]](items V, active *ui.Signal[string], o DocTOCOptions) ui.Element {
	def(&o.Title, "On this page")
	bad := fmt.Sprintf("content: DocTOC %q needs headings and an active one", o.Title)
	read := kit.List[Heading](items)
	if read == nil || active == nil {
		panic(bad)
	}
	id := func(h Heading) string { return h.ID }
	all := listed(read, id, func(list []Heading) {
		for _, h := range list {
			if h.Depth < 0 || h.Depth > 2 {
				panic(fmt.Sprintf("content: DocTOC heading %q needs depth 0 to 2", h.Title))
			}
		}
		distinct("DocTOC", list, func(h Heading) string { return h.Title }, id)
	})
	if len(all.all.Peek()) == 0 {
		panic(bad)
	}
	at := ui.NewMemo(func() int {
		i := all.index(active.Get())
		// A list may empty later, never lose the active heading.
		if i < 0 && len(all.all.Get()) > 0 {
			panic(bad)
		}
		return max(i, 0)
	})
	c := ui.Current()
	root := kit.Arrive(ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleGroup), noted, 0)
	return root.Children(func() {
		mute(o.Title, 0.72, bold, fullLine)
		list := ui.Column().Style(filled)
		mark := ui.AnimateTo(func() float32 { return float32(at.Get()) }, ui.Snappy)
		list.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			n := len(all.all.Peek())
			if n == 0 {
				return
			}
			row := r.H / float32(n)
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 1, H: r.H}, s.Palette.Border, 0)
			p.Fill(ui.Rect{X: r.X, Y: r.Y + mark.Peek()*row + row*0.2, W: row / 14, H: row * 0.6}, s.Palette.Accent, row/28)
		}))
		ui.Effect(func() {
			mark.Get()
			all.all.Get()
			list.Repaint()
		})
		list.Children(func() {
			all.each(func(id string, item func() Heading) {
				on := func() bool { return active.Get() == id }
				title := func() string { return item().Title }
				inset := func() float32 { return c.Theme().Space(3 + 3*float32(item().Depth)) }
				b := ui.ButtonBase().BaseStyle(entryBase).Style(s.PaddingLeft(inset), either(on, entryLit, entryDim)).Label(title).Checked(on)
				b.OnClick(func() {
					if active.Peek() == id {
						return
					}
					active.Set(id)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("DocTOC", "active", "index", ui.Untrack(func() int { return all.index(id) }))
				}).Children(func() { say(title, 0.8, restLine) })
			})
		})
	})
}
