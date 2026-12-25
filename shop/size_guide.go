package shop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SizeRow is one size guide row.
type SizeRow struct {
	ID, Size, Chest, Waist string
}

// SizeGuideOptions word the button and column heads.
type SizeGuideOptions struct{ Guide, Size, Chest, Waist string }

// SizeGuide opens a striped size table popover; cue Open.
func SizeGuide[V ui.ListValue[SizeRow]](sizes V, open *ui.Signal[bool], o SizeGuideOptions) ui.Element {
	const text = "shop: SizeGuide needs rows and open state"
	read := kit.List[SizeRow](sizes)
	if read == nil || open == nil {
		panic(text)
	}
	def(&o.Guide, "Size guide")
	def(&o.Size, "Size")
	def(&o.Chest, "Chest")
	def(&o.Waist, "Waist")
	list := listed(read, func(r SizeRow) string { return r.ID }, fmt.Sprintf("shop: SizeGuide %q", o.Guide), func(all []SizeRow) {
		if len(all) == 0 {
			panic(text)
		}
		for _, r := range all {
			if r.Size == "" || r.Chest == "" || r.Waist == "" {
				panic(fmt.Sprintf("shop: SizeGuide row %q needs every cell", r.Size))
			}
		}
	})
	ui.Effect(func() { list.all.Get() }) // a closed guide checks its rows too
	root := ui.Box().Style(hug)
	return root.Children(func() {
		b := kit.Press(ui.ButtonBase().BaseStyle(middle).Label(o.Guide).Style(pill, option,
			s.When(open, s.BorderColor(s.Palette.Accent), s.Background(s.Palette.SurfaceHover))))
		b.OnClick(toggle(root, "SizeGuide", open)).Children(func() {
			ui.Row().BaseStyle(row, s.Gap(6), s.Padding(6, 12)).Children(func() {
				glyph("ruler", 14).Style(muted)
				ui.Text(o.Guide).Style(size(0.85), kept)
			})
		})
		ui.PopoverBase(b, dismissed(root, "SizeGuide", open), func(p ui.Element) {
			panel(p.Role(ui.RoleTable).Label(o.Guide), -4, s.Width(288), s.Padding(8))
			sizeCells(ui.RoleColumnHeader, always(SizeRow{Size: o.Size, Chest: o.Chest, Waist: o.Waist})).
				Style(bold, muted, s.Background(s.Palette.Surface))
			reading(o.Guide, s.MaxHeight(256)).AutoFocus().Children(func() {
				stagger := kit.Stagger()
				list.each(func(id string, r func() SizeRow) {
					stagger(sizeCells(ui.RoleCell, r).Style(s.Background(func() s.Color {
						return s.Palette.Surface.Alpha(0.5 * unit(list.place(id)()%2 == 1))
					})))
				})
			})
		})
	})
}

// sizeCells is a table row of three even cells.
func sizeCells(role ui.AccessRole, r func() SizeRow) ui.Element {
	return ui.Row().Style(filled, kept, s.Radius(kit.Space(1))).Role(ui.RoleRow).Children(func() {
		for _, v := range []func() string{func() string { return r().Size }, func() string { return r().Chest }, func() string { return r().Waist }} {
			ui.Text(v).BaseStyle(s.Padding(6, 8)).Style(size(0.8), share).Role(role)
		}
	})
}
