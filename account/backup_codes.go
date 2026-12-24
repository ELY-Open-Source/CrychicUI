package account

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BackupCode is one recovery code; codes may repeat, IDs not.
type BackupCode struct{ ID, Code string }

// BackupCodesOptions word the card; Copied takes the code number.
type BackupCodesOptions struct{ Title, Subtitle, Copied string }

// BackupCodes copies recovery codes; cue Pop.
func BackupCodes[V ui.ListValue[BackupCode]](codes V, copied *ui.Signal[string], o BackupCodesOptions) ui.Element {
	const bad = "account: BackupCodes needs codes and state"
	read := kit.List[BackupCode](codes)
	if read == nil || copied == nil {
		panic(bad)
	}
	id := func(it BackupCode) string { return it.ID }
	all := listed("BackupCodes", read, id, func(list []BackupCode) {
		if len(list) == 0 || copied.Get() != "" && !slices.Contains(column(list, id), copied.Get()) {
			panic(bad)
		}
		for _, it := range list {
			if it.Code == "" {
				panic("account: BackupCodes code must not be empty")
			}
		}
	})
	def(&o.Title, "Backup codes")
	def(&o.Subtitle, "Each code works once. Keep them somewhere safe.")
	def(&o.Copied, "Code %02d copied")
	c := ui.Current()
	root := card(formBase).Role(ui.RoleGroup)
	return root.Children(func() {
		head("key-square", o.Title, o.Subtitle)
		ui.Box().BaseStyle(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(8)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			all.each(func(id string, item func() BackupCode) {
				on := func() bool { return copied.Get() == id }
				code := func() string { return item().Code }
				b := kit.Press(ui.ButtonBase().BaseStyle(row, s.Gap(8), s.Padding(8, 10)).Label(code).Checked(on).Style(s.MinWidth(0),
					rounded(1), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
					s.Checked(s.Background(s.Palette.Success.Alpha(0.12)), s.BorderColor(s.Palette.Success))))
				kit.OnClick(stagger(b), sound.Pop, func() {
					c.WriteClipboard(ui.Untrack(code))
					if copied.Peek() != id {
						copied.Set(id)
						root.SetChanged()
					}
					kit.Log("BackupCodes", "copied", "index", all.index(id))
				}).Children(func() {
					kit.Muted(func() string { return fmt.Sprintf("%02d", all.at(id)+1) }).Style(size(0.7), kept)
					ui.Text(code).Style(mono, size(0.85), bold, s.Grow(1), single)
					ui.DynamicOn(on, func(on bool) {
						if on {
							kit.Arrive(glyph("check", 14).Style(s.TextColor(s.Palette.Success)), kit.From{Scale: 0.4, Fade: 1}, 0)
						} else {
							glyph("copy", 14).Style(muted)
						}
					})
				})
			})
		})
		ui.Show(func() bool { return copied.Get() != "" }, func() {
			text := func() string { return fmt.Sprintf(o.Copied, all.at(copied.Get())+1) }
			kit.Arrive(kit.Muted(text).Style(size(0.75)), kit.From{Fade: 1}, 0)
		})
	})
}
