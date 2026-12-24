package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// shine lifts Base to Glint in a band at At.
var shine = shader.MustCompile(`package main

var Base vec4
var Glint vec4
var At float

func Fragment(dst vec4, pos vec2) vec4 {
	x := pos.x / rectSize().x
	c := mix(Base, Glint, smoothstep(0.15, 0, abs(x-At)))
	return vec4(c.rgb*c.a, c.a)
}
`)

// ShinyText passes a sheen over muted text in a loop.
func ShinyText[V ui.StringValue](text V) ui.Element {
	return shining(text, 2500*time.Millisecond, func(p *ui.Painter, r ui.Rect, k float32, words func(col s.Color)) {
		t := p.Theme()
		o := shader.Options{Uniforms: map[string]any{"Base": t.TextMuted, "Glint": t.Text, "At": -0.2 + 1.4*k}}
		shine.Fill(p, r, o, func() { words(t.Text) })
	})
}
