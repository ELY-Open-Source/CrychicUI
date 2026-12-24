package fx

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// frost tints the blurred backdrop by Tint.
var frost = shader.MustCompile(`package main

var Tint vec4

func Fragment(dst vec4, pos vec2) vec4 {
	b := backdropSample(pos)
	return mix(b, vec4(Tint.rgb, 1), Tint.a)
}
`)

// Frosted is a panel that blurs what lies behind it.
func Frosted(content func()) ui.Element {
	if content == nil {
		panic("fx: Frosted needs content")
	}
	root := ui.Box().BaseStyle(s.Padding(16)).Style(rimmed, s.Radius(kit.Radius(1))).
		Draw(func(p *ui.Painter, r ui.Rect) {
			t := p.Theme()
			frost.Draw(p, r, shader.Options{BackdropBlur: t.Space(3), Radius: t.Radius,
				Uniforms: map[string]any{"Tint": t.Surface.Alpha(0.6)}})
		})
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0).Children(content)
}
