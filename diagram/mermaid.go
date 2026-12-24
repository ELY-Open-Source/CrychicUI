package diagram

import (
	"errors"
	"fmt"
	"reflect"

	pele "github.com/Broderick-Westrope/pele-go"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MermaidOptions tune a Mermaid.
type MermaidOptions struct {
	// Label names the diagram; empty takes the source's title.
	Label func() string
	// Failed heads the error box; empty is English.
	Failed string
}

// inputs are what a scene is made from.
type inputs struct {
	source, font string
	pal          palette
	size         float32
}

// drawn is one render: its scene or its error.
type drawn struct {
	sc    *scene
	err   error
	bytes int
}

// blank stands in for the scene of a failed diagram.
var blank = scene{w: 1, h: 1}

// Mermaid draws Mermaid source in theme colors, shrunk to fit.
func Mermaid[V ui.StringValue](source V, o MermaidOptions) ui.Element {
	if kit.IsNil(source) {
		panic("diagram: Mermaid requires non-nil source")
	}
	c, read := ui.Current(), words(source)
	in := ui.NewMemo(func() inputs {
		t := c.Theme()
		return inputs{source: read(), font: t.Font, pal: themed(t), size: t.Rem(1)}
	})
	now := ui.NewMemo(func() *drawn {
		v := in.Get()
		sc, err := render(v.source, v.pal, v.size, v.font)
		if err != nil {
			sc = &blank
		}
		return &drawn{sc: sc, err: err, bytes: len(v.source)}
	})
	ui.Watch(now.Get, func(d, _ *drawn) { report(d) })
	root := ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Show(func() bool { return now.Get().err == nil }, func() { plot(now, o.Label) }, func() { failed(now, o.Failed) })
	})
	return kit.Arrive(root, kit.From{Y: 6, Fade: 1}, 0)
}

// words reads any text value.
func words[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	fixed := reflect.ValueOf(v).String()
	return func() string { return fixed }
}

// plot draws the scene at its own size or smaller.
func plot(now *ui.Memo[*drawn], label func() string) {
	el := ui.Box().Style(s.Width(s.Fill), s.MaxWidth(func() float32 { return now.Get().sc.w }),
		s.AspectRatio(func() float32 { sc := now.Get().sc; return sc.w / sc.h })).
		Role(ui.RoleImage).Label(func() string {
		if label != nil {
			if name := label(); name != "" {
				return name
			}
		}
		if title := now.Get().sc.title; title != "" {
			return title
		}
		return "Diagram"
	}).Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) { now.Peek().sc.paint(p, r) }))
	ui.Effect(func() {
		now.Get()
		el.Repaint()
	})
}

// themed maps Pele's tokens to the theme.
func themed(t *ui.Theme) palette {
	accent, success, warning, danger := t.Resolve(t.Accent), t.Resolve(t.Success), t.Resolve(t.Warning), t.Resolve(t.Danger)
	text, muted := t.Resolve(t.Text), t.Resolve(t.TextMuted)
	return palette{bg: t.Resolve(t.Background), fg: text, muted: muted, line: text, surface: t.Resolve(t.Surface),
		alt: t.Resolve(t.SurfaceHover), border: t.Resolve(t.Border), accent: accent, critical: danger, radius: t.Radius,
		series: [8]s.Color{accent, success, warning, danger, accent.Mix(success, 0.5),
			warning.Mix(danger, 0.5), accent.Mix(danger, 0.5), muted}}
}

// report logs one render, never the source.
func report(d *drawn) {
	var pe *pele.Error
	switch {
	case d.err == nil:
		kit.Log("Mermaid", "drew", "bytes", d.bytes, "runs", len(d.sc.runs), "width", d.sc.w, "height", d.sc.h)
	case errors.As(d.err, &pe):
		kit.Log("Mermaid", "failed", "bytes", d.bytes, "code", pe.Code, "line", pe.Line, "column", pe.Column)
	default:
		kit.Log("Mermaid", "failed", "bytes", d.bytes, "code", "walk")
	}
}

// failed shows the error; Pele's gets its line and column.
func failed(now *ui.Memo[*drawn], title string) {
	if title == "" {
		title = "Diagram failed"
	}
	feedback.Alert(feedback.ToneDanger, title, func() string {
		err := now.Get().err
		// The branch may read once more after a fix.
		if err == nil {
			return ""
		}
		var pe *pele.Error
		if errors.As(err, &pe) && pe.Line > 0 {
			return fmt.Sprintf("%d:%d %s", pe.Line, pe.Column, err)
		}
		return err.Error()
	})
}

// halo is where an outlined text's stroke is stamped.
var halo = [8][2]float32{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-0.7, -0.7}, {0.7, -0.7}, {-0.7, 0.7}, {0.7, 0.7}}

// paint draws the scene scaled to r's width.
func (sc *scene) paint(p *ui.Painter, r ui.Rect) {
	k := r.W / sc.w
	view := ui.Scaling(k, k).Then(ui.Translation(r.X, r.Y))
	for _, run := range sc.runs {
		p.Transform(run.t.Then(view), func() {
			for _, m := range run.marks {
				switch {
				case m.text != nil && m.halo > 0:
					for _, at := range halo {
						p.TextSpans(m.text, m.spans, m.x+at[0]*m.halo, m.y+at[1]*m.halo, m.fill)
					}
				case m.text != nil:
					p.TextSpans(m.text, m.spans, m.x, m.y, m.fill)
				default:
					if m.fill.A > 0 {
						p.FillPath(m.path, m.fill)
					}
					if m.stroke.A > 0 {
						p.StrokePath(m.path, m.width, m.stroke)
					}
				}
			}
		})
	}
}
