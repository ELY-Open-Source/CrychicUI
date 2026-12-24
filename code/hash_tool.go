package code

import (
	"crypto/sha256"
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HashToolOptions name the field and the copy button.
type HashToolOptions struct {
	Text, Copy string
	// OnCopy runs once the digest is on the clipboard.
	OnCopy func()
}

var (
	hashBody   = s.Of(down, s.Gap(12), s.Padding(12))
	digestBase = s.Of(across, s.Wrap(true), s.Gap(6))
	digestFade = s.Of(ui.Animate(&ui.Transition{Animation: ui.Smooth, Opacity: true}), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
)

// HashTool shows the SHA-256 of text in blocks; digests cross-fade.
func HashTool(label string, text *ui.Signal[string], o HashToolOptions) ui.Element {
	if label == "" || text == nil {
		panic(fmt.Sprintf("code: HashTool %q needs a label and a bound text", label))
	}
	def(&o.Text, "Text to hash")
	def(&o.Copy, "Copy")
	digest := ui.NewMemo(func() string { return fmt.Sprintf("%x", sha256.Sum256([]byte(text.Get()))) })
	root := kit.Card().Style(fill).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		kit.CardHead("fingerprint", label, func() {
			typography.Bytes(func() int64 { return int64(len(text.Get())) }).Style(muted, font(0.75))
		})
		ui.Column().BaseStyle(hashBody).Style(fill).Children(func() {
			ui.TextArea(text).Placeholder(o.Text).Lines(2, 5).Label(o.Text).Style(mono, fill).OnChange(func() { edited(root, "HashTool") })
			ui.Row().BaseStyle(resultBox).Style(boxed, rounded()).Children(func() {
				ui.Box().Style(grows).Children(func() {
					// Keyed by digest: old fades out, new fades in.
					ui.DynamicOn(digest.Get, func(sum string) {
						ui.Row().BaseStyle(digestBase).Style(fill, digestFade).Label(sum).Children(func() {
							for i := 0; i < len(sum); i += 8 {
								block := ui.Text(sum[i:i+8]).Style(mono, fixed, font(0.8))
								if i/8%2 == 1 {
									block.Style(muted)
								}
							}
						})
					})
				})
				button.CopyButton(o.Copy, digest, copied(o.OnCopy, func() { kit.Log("HashTool", "copied") }))
			})
		})
	})
}
