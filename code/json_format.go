package code

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// JSONFormatOptions are the copy knobs of JSONFormat.
type JSONFormatOptions struct {
	Format, Minify, Valid, Invalid, Text string
	FormatError                          func(err error) string
}

var badBase = s.Of(flush, s.Gap(8), s.Padding(8))

// JSONFormat formats or minifies JSON; cue Success, Error.
func JSONFormat(label string, text *ui.Signal[string], o JSONFormatOptions) ui.Element {
	if label == "" || text == nil {
		panic(fmt.Sprintf("code: JSONFormat %q needs a label and a bound text", label))
	}
	def(&o.Format, "Format")
	def(&o.Minify, "Minify")
	def(&o.Valid, "Valid")
	def(&o.Invalid, "Invalid")
	def(&o.Text, "JSON")
	if o.FormatError == nil {
		o.FormatError = func(err error) string { return "invalid JSON: " + err.Error() }
	}
	bad := ui.NewSignal("")
	root := kit.Card().Style(fill).Role(ui.RoleGroup).Label(label)
	apply := func(pretty bool) {
		out, err := reshape(text.Peek(), pretty)
		if err != nil {
			bad.Set(o.FormatError(err))
			root.SetChanged()
			sound.Play(sound.Error)
			kit.Log("JSONFormat", "invalid")
			return
		}
		text.Set(out)
		bad.Set("")
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log("JSONFormat", "reshaped", "pretty", pretty)
	}
	return root.Children(func() {
		kit.CardHead("braces", label, func() {
			typography.Bytes(func() int64 { return int64(len(text.Get())) }).Style(muted, font(0.75))
			ui.Show(func() bool { return json.Valid([]byte(text.Get())) },
				func() { kit.Chip(o.Valid, s.Palette.Success) }, func() { kit.Chip(o.Invalid, s.Palette.Danger) })
		})
		ui.Column().BaseStyle(toolBody).Style(fill).Children(func() {
			ui.TextArea(text).Lines(4, 10).Label(o.Text).Style(mono, fill).OnChange(func() {
				bad.Set("")
				edited(root, "JSONFormat")
			})
			ui.Show(func() bool { return bad.Get() != "" }, func() {
				ui.Row().BaseStyle(badBase).Style(fill, rounded(), dangerWash, kit.Enter).Children(func() {
					ui.Icon(iconXCircle).Style(square(14), s.TextColor(s.Palette.Danger))
					ui.Text(held(bad)).Style(grows, s.TextColor(s.Palette.Danger), font(0.8))
				})
			})
			ui.Row().BaseStyle(snippetHead).Children(func() {
				action(o.Format, "wand-sparkles", primary, func() { apply(true) })
				action(o.Minify, "fold-horizontal", quiet, func() { apply(false) })
			})
		})
	})
}

// held keeps the last message while its row fades out.
func held(message *ui.Signal[string]) func() string {
	last := ""
	return func() string {
		if now := message.Get(); now != "" {
			last = now
		}
		return last
	}
}

// reshape indents or compacts src, one JSON value.
func reshape(src string, pretty bool) (string, error) {
	dec := json.NewDecoder(strings.NewReader(src))
	dec.UseNumber()
	var v, extra any
	if err := dec.Decode(&v); err != nil {
		return "", err
	}
	if dec.Decode(&extra) != io.EOF {
		return "", fmt.Errorf("more than one JSON value")
	}
	var out bytes.Buffer
	var err error
	if trimmed := []byte(strings.TrimSpace(src)); pretty {
		err = json.Indent(&out, trimmed, "", "  ")
	} else {
		err = json.Compact(&out, trimmed)
	}
	if err != nil {
		panic(fmt.Sprintf("code: JSONFormat cannot reshape validated JSON: %v", err))
	}
	return out.String(), nil
}
