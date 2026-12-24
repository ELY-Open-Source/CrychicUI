package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// field colors Cell-sized cells A, B, C by three sines.
var field = shader.MustCompile(`package main

var A vec4
var B vec4
var C vec4
var T float
var Cell float

func Fragment(dst vec4, pos vec2) vec4 {
	u := (floor(pos/Cell) + 0.5) * Cell / rectSize()
	v := sin(6.2832*(1.5*u.x+T)) + sin(6.2832*(2*u.y-T)) + sin(6.2832*(u.x+u.y+2*T))
	f := v/6 + 0.5
	c := mix(mix(A, B, smoothstep(0, 0.5, f)), C, smoothstep(0.5, 1, f))
	return vec4(c.rgb*c.a, c.a)
}
`)

// Plasma colors cells by moving sine fields behind content.
func Plasma(content func()) ui.Element {
	return scene(content).Draw(loops(10*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		mute := func(col s.Color) s.Color { return mix(t, col, t.Surface, 0.55) }
		field.Draw(p, r, shader.Options{Radius: t.Radius, Uniforms: map[string]any{"A": mute(t.Accent), "B": mute(t.Success),
			"C": mute(t.Warning), "T": k, "Cell": t.Space(2)}})
	})).Children(content)
}
