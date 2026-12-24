package code

import (
	"encoding/base64"
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Base64ToolOptions are the copy knobs of Base64Tool.
type Base64ToolOptions struct {
	Encode, Decode, Invalid string
	// YourText and Base64 name the two panes.
	YourText, Base64, Copy string
	// OnCopy runs once the result is on the clipboard.
	OnCopy func()
}

var (
	toolBody  = s.Of(down, s.Gap(8), s.Padding(12))
	turnRow   = s.Of(middle, s.Gap(8))
	resultBox = s.Of(across, s.Gap(8), s.Padding(8, 4, 8, 12))
	boxed     = s.Of(fill, s.Background(s.Palette.Surface), framed)
)

// converted is a tool's result; bad input has none.
type converted struct {
	out string
	bad bool
}

// Base64Tool encodes or decodes between two panes; cue Tick.
func Base64Tool(label string, text *ui.Signal[string], encode *ui.Signal[bool], o Base64ToolOptions) ui.Element {
	if label == "" || text == nil || encode == nil {
		panic(fmt.Sprintf("code: Base64Tool %q needs a label and bound values", label))
	}
	def(&o.Encode, "Encode")
	def(&o.Decode, "Decode")
	def(&o.Invalid, "invalid base64")
	def(&o.YourText, "Text")
	def(&o.Base64, "Base64")
	def(&o.Copy, "Copy")
	result := ui.NewMemo(func() converted {
		if encode.Get() {
			return converted{out: base64.StdEncoding.EncodeToString([]byte(text.Get()))}
		}
		b, err := base64.StdEncoding.DecodeString(text.Get())
		return converted{string(b), err != nil}
	})
	out := func() string { return result.Get().out }
	bad := func() bool { return result.Get().bad }
	pane := func(plain bool) func() string {
		return func() string {
			if encode.Get() == plain {
				return o.YourText
			}
			return o.Base64
		}
	}
	root := kit.Card().Style(fill).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		kit.CardHead("binary", label, func() {
			pair(o.Encode, o.Decode, "lock", "lock-open", encode.Get, func(to bool) {
				if to == encode.Peek() {
					return
				}
				encode.Set(to)
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("Base64Tool", map[bool]string{true: "encode", false: "decode"}[to])
			})
		})
		ui.Column().BaseStyle(toolBody).Style(fill).Children(func() {
			captioned(pane(true), func() {
				ui.TextArea(text).Lines(2, 5).Label(pane(true)).Style(mono, fill).OnChange(func() { edited(root, "Base64Tool") })
			})
			ui.Row().BaseStyle(turnRow).Style(fill).Children(func() {
				typography.Bytes(func() int64 { return int64(len(text.Get())) }).Style(muted, font(0.7))
				ui.Icon(svg("arrow-down")).Style(square(16), muted, snappy, s.When(func() bool { return !encode.Get() }, s.Rotate(180)))
				typography.Bytes(func() int64 { return int64(len(out())) }).Style(muted, font(0.7))
			})
			fieldLabel(pane(false))
			ui.Row().BaseStyle(resultBox).Style(boxed, rounded()).Children(func() {
				ui.Show(bad, func() {
					ui.Icon(iconXCircle).Style(square(14), s.TextColor(s.Palette.Danger))
					ui.Text(o.Invalid).Style(s.Grow(1), s.TextColor(s.Palette.Danger), font(0.85))
				}, func() {
					ui.Text(out).Style(mono, grows, font(0.85)).ContentTransition(cross)
				})
				button.CopyButton(o.Copy, out, copied(o.OnCopy, func() {
					kit.Log("Base64Tool", "copied", "bytes", len(result.Peek().out))
				})).Disabled(func() bool { return bad() || out() == "" })
			})
		})
	})
}
