package marketing

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PromoBannerOptions word the strip; Copy takes the code.
type PromoBannerOptions struct {
	Copy, Copied string
	// OnCopy runs once the code is copied.
	OnCopy func()
}

var (
	promoBase = s.Of(across, s.Wrap(true), s.Gap(12), s.Padding(10, 16))
	promoLook = s.Of(filled, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
	codeBase  = s.Of(across, s.Justify(s.Center), s.Gap(6), s.Padding(6, 12))
	codeLook  = s.Of(kept, pill, s.BorderStyle(s.Dashed), s.BorderWidth(1), s.BorderColor(s.Palette.AccentText.Alpha(0.7)),
		s.Background(s.Palette.AccentText.Alpha(0.12)), s.Hover(s.Background(s.Palette.AccentText.Alpha(0.24))))
)

// PromoBanner is a promo strip whose code copies; cue Pop.
func PromoBanner[V ui.StringValue](text string, code V, o PromoBannerOptions) ui.Element {
	def(&o.Copy, "Copy code %s")
	def(&o.Copied, "Copied")
	read := str(code)
	now := ui.NewMemo(func() string {
		v := read()
		if blank(text) || blank(v) {
			panic(fmt.Sprintf("marketing: PromoBanner %q needs text and a code", v))
		}
		return v
	})
	c, held, stop := ui.Current(), ui.NewSignal(""), func() {}
	ui.OnCleanup(func() { stop() })
	copied := func() bool { return held.Get() == now.Get() }
	root := ui.Box().BaseStyle(promoBase).Style(promoLook, s.Radius(kit.Radius(1.5))).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Y: -8, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(10)).Style(flexible, s.Basis(kit.Space(40))).Children(func() {
			glyph("ticket", 18)
			say(text, 0.86, bold, flexible)
		})
		b := kit.Press(ui.ButtonBase().BaseStyle(codeBase).Style(codeLook).Label(func() string { return fmt.Sprintf(o.Copy, now.Get()) }))
		kit.OnClick(b, sound.Pop, func() {
			c.WriteClipboard(now.Peek())
			held.Set(now.Peek())
			stop()
			stop = c.After(2*time.Second, func() { held.Set("") })
			kit.Log("PromoBanner", "copied")
			if o.OnCopy != nil {
				o.OnCopy()
			}
		}).Children(func() {
			say(func() string {
				if copied() {
					return o.Copied
				}
				return now.Get()
			}, 0.84, bold, kept, line).BaseStyle(s.MaxWidth(160)).ContentTransition(ui.ContentTransition{})
			ui.Icon(func() *ui.SVG {
				if copied() {
					return icon.Must("check")
				}
				return icon.Must("copy")
			}).ContentTransition(ui.ContentTransition{}).Style(s.Size(14), kept)
		})
	})
}
