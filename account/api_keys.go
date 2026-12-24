package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// APIKey is one masked account API key; Created is optional.
type APIKey struct {
	ID, Name, Prefix, Secret, Created string
	Revoked                           bool
}

// APIKeysOptions word the card; Label takes action and key name.
type APIKeysOptions struct {
	Title, Copy, Copied, Revoke, Revoked, Label string
	// OnCopy runs as the user copies a key.
	OnCopy func(id string)
}

// copiedKey is the key last copied, with its secret then.
type copiedKey struct{ id, secret string }

// APIKeys copies and revokes masked keys; cue Pop, Delete.
func APIKeys(keys *ui.Signal[[]APIKey], o APIKeysOptions) ui.Element {
	const bad = "account: APIKeys needs keys"
	if keys == nil {
		panic(bad)
	}
	all := listed("APIKeys", keys.Get, func(k APIKey) string { return k.ID }, func(list []APIKey) {
		if len(list) == 0 {
			panic(bad)
		}
		for _, k := range list {
			if k.Name == "" || k.Prefix == "" || k.Secret == "" {
				panic(fmt.Sprintf("account: APIKeys %q needs a name, prefix and secret", k.ID))
			}
		}
	})
	def(&o.Title, "API keys")
	def(&o.Copy, "Copy")
	def(&o.Copied, "Copied")
	def(&o.Revoke, "Revoke")
	def(&o.Revoked, "Revoked")
	def(&o.Label, "%s %s")
	c, copied := ui.Current(), ui.NewSignal(copiedKey{})
	root := card().Role(ui.RoleList)
	return root.Children(func() {
		counted("key", o.Title, func() string { return fmt.Sprint(all.count(func(k APIKey) bool { return !k.Revoked })) })
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			stagger := kit.Stagger()
			all.each(func(id string, item func() APIKey) {
				revoked := func() bool { return item().Revoked }
				done := func() bool { return copied.Get() == copiedKey{id, item().Secret} }
				copy := func() {
					c.WriteClipboard(ui.Untrack(item).Secret)
					copied.Set(copiedKey{id, ui.Untrack(item).Secret})
					sound.Play(sound.Pop)
					kit.Log("APIKeys", "copied", "index", all.index(id))
					if o.OnCopy != nil {
						o.OnCopy(id)
					}
				}
				revoke := func() {
					i := all.index(id)
					change(keys, i, func(k *APIKey) { k.Revoked = true })
					root.SetChanged()
					sound.Play(sound.Delete)
					kit.Log("APIKeys", "revoked", "index", i)
				}
				stagger(listRow()).Children(func() {
					tile(always("key"), pick(revoked, s.Palette.TextMuted, s.Palette.Accent), 9)
					lines(func() {
						headline(func() string { return item().Name }).Style(s.When(revoked, muted, s.Strikethrough(true)))
						metas(func() {
							meta(func() string { return item().Prefix + "••••••••" }).Style(mono)
							ui.Show(func() bool { return item().Created != "" }, func() {
								dot()
								meta(func() string { return item().Created })
							})
						})
					})
					ui.Show(revoked, func() { kit.Chip(o.Revoked, s.Palette.Danger) }, func() {
						label := func(action func() string) func() string {
							return func() string { return fmt.Sprintf(o.Label, action(), item().Name) }
						}
						look := s.Of(muted, plain)
						b := roundButton(label(pick(done, o.Copied, o.Copy)), look, func() {
							swap(pick(done, "check", "copy"), 16, kit.From{Scale: 0.5, Fade: 1})
						})
						b.Style(s.When(done, s.TextColor(s.Palette.Success))).OnClick(copy)
						outline(label(always(o.Revoke)), o.Revoke, "", s.Palette.Danger).OnClick(revoke)
					})
				})
			})
		})
	})
}
