package devtools

import (
	"fmt"
	"maps"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Secret is one stored secret; Updated is optional.
type Secret struct{ Name, Value, Updated string }

// SecretsOptions word the panel; Reveal and Hide take the name.
type SecretsOptions struct{ Title, Reveal, Hide, Empty string }

// mask hides a secret without telling its length.
const mask = "••••••••••••"

// Secrets lists masked secrets; reveal reports a change; cue Toggle.
func Secrets[V ui.ListValue[Secret]](secrets V, o SecretsOptions) ui.Element {
	def(&o.Title, "Secrets")
	read, name := listed[Secret](secrets), func(v Secret) string { return v.Name }
	now := checked(func() []Secret {
		all := read()
		for _, v := range all {
			if v.Value == "" {
				panic(fmt.Sprintf("devtools: Secrets %q needs a value", v.Name))
			}
		}
		unique("Secrets", column(all, name))
		return all
	})
	def(&o.Reveal, "Reveal %s")
	def(&o.Hide, "Hide %s")
	def(&o.Empty, "No secrets")
	shown := ui.NewSignalFunc(map[string]bool{}, nil)
	root := card(ui.RoleList)
	return root.Children(func() {
		kit.CardHead("lock", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(len(now.Get())) }, s.Palette.Accent)
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			ui.Show(func() bool { return len(now.Get()) == 0 }, func() { empty("lock", o.Empty) })
			arrive := kit.Stagger()
			rows(now.Get, name, func(k string, secret func() Secret) {
				at, open := place(now.Get, name, k), func() bool { return shown.Get()[k] }
				arrive(hoverRow(rowBase)).Children(func() {
					secretWords(k, secret, open)
					secretEye(k, open, o, func() {
						next := maps.Clone(shown.Peek())
						next[k] = !next[k]
						shown.Set(next)
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("Secrets", "revealed", "index", ui.Untrack(at), "shown", next[k])
					})
				})
			})
		})
	})
}

// secretWords is a secret's lock, name and masked value.
func secretWords(name string, secret func() Secret, open func() bool) {
	popped := kit.From{Scale: 0.8, Fade: 1}
	ui.Show(open, func() {
		kit.Arrive(tile("lock-open", always(s.Palette.Warning), 8), popped, 0)
	}, func() {
		kit.Arrive(tile("lock", always(s.Palette.TextMuted), 8), popped, 0)
	})
	ui.Column().BaseStyle(s.Gap(3)).Style(flexible).Children(func() {
		ui.Box().BaseStyle(metaBase).Style(filled).Children(func() {
			ui.Text(name).BaseStyle(s.MaxWidth(160)).Style(mono, rem(0.78), bold, kept, s.SingleLine(true))
			updated := func() string { return secret().Updated }
			given(updated, func() {
				dot()
				kit.Muted(updated).Style(rem(0.68), thin)
			})
		})
		line := func(e ui.Element) { kit.Arrive(e.Style(mono, rem(0.75), fullLine), kit.From{X: -4, Fade: 1}, 0) }
		ui.Show(open, func() {
			line(ui.Text(func() string { return secret().Value }))
		}, func() {
			line(kit.Muted(mask))
		})
	})
}

// secretEye shows or hides one secret.
func secretEye(name string, open func() bool, o SecretsOptions, toggle func()) {
	b := kit.Press(ui.ButtonBase().BaseStyle(centered, s.Size(32)).Style(kept, round, snappy, muted,
		s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.Background(s.Palette.Warning.Alpha(0.15)))))
	b.Label(func() string {
		if open() {
			return fmt.Sprintf(o.Hide, name)
		}
		return fmt.Sprintf(o.Reveal, name)
	}).Checked(open).OnClick(toggle).Children(func() {
		glyph(func() string {
			if open() {
				return "eye-off"
			}
			return "eye"
		}, 16)
	})
}
