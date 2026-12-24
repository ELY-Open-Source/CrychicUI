package fx

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// corners blends four corner colors across the box.
var corners = shader.MustCompile(`package main

var TL vec4
var TR vec4
var BL vec4
var BR vec4

func Fragment(dst vec4, pos vec2) vec4 {
	u := pos / rectSize()
	u = u * u * (3 - 2*u)
	c := mix(mix(TL, TR, u.x), mix(BL, BR, u.x), u.y)
	return vec4(c.rgb*c.a, c.a)
}
`)

// Mesh shifts a four-corner color mesh behind content.
func Mesh(content func()) ui.Element {
	return scene(content).Draw(loops(16*time.Second, func(p *ui.Painter, r ui.Rect, phase float32) {
		t, k := p.Theme(), 4*phase
		cols, step, f := palette(t), int(k), k-float32(math.Floor(float64(k)))
		corner := func(i int) s.Color {
			return mix(t, mix(t, cols[(i+step)%4], cols[(i+step+1)%4], f), t.Surface, 0.5)
		}
		corners.Draw(p, r, shader.Options{Radius: t.Radius, Uniforms: map[string]any{"TL": corner(0), "TR": corner(1),
			"BR": corner(2), "BL": corner(3)}})
	})).Children(content)
}
