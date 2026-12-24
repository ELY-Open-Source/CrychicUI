package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	segmentTrack = s.Of(line, s.AlignSelf(s.Start), s.Gap(2), s.Padding(2))
	segmentThumb = s.Of(cover, s.Background(s.Palette.Background), s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: kit.Shade(0.12)}))
	segmentFace  = s.Of(across, s.Gap(6), s.Padding(4, 12))
	segmentIcon  = s.Of(across, s.Padding(6))
	trackLook    = s.Of(s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
)

// SegmentItem is a segment's label and optional Lucide icon.
type SegmentItem struct{ ID, Label, Icon string }

func segmentID(it SegmentItem) string { return it.ID }

type thumbMatch struct{ of *int }

// slides moves one control's thumb between its rows.
func slides() s.Attr {
	return ui.Animate(&ui.Transition{Animation: ui.Snappy, Match: thumbMatch{new(int)}})
}

// segmentControl is a segmented control whose thumb slides.
func segmentControl(component, label string, read func() []SegmentItem, selected *ui.Signal[string], iconOnly bool) ui.Element {
	name := who(component, label)
	invalid := name + " needs a label, items and a valid selection"
	if read == nil || label == "" || selected == nil {
		panic("choice: " + invalid)
	}
	items := entries(name, func() []SegmentItem {
		now := read()
		if len(now) == 0 {
			panic("choice: " + invalid)
		}
		return now
	}, segmentID, func(it SegmentItem) string { return it.Label }, func(it SegmentItem) {
		if iconOnly && (it.Icon == "" || it.Label == "") {
			panic("choice: " + name + " items need an icon and a label")
		}
	})
	oneOf(invalid, label, items, segmentID, selected)
	face := segmentFace
	if iconOnly {
		face = segmentIcon
	}
	r, slide := corner(-0.5, 0), slides()
	return picker(func() {
		kit.Log(component, "selected", "index", place(items(), segmentID, selected.Peek()))
	}, func(heard func(ui.Element) ui.Element) {
		ui.For(items, segmentID, func(it SegmentItem) {
			seg := heard(ui.RadioBase(selected, it.ID)).Label(it.Label).BaseStyle(center).Style(s.Radius(r))
			if iconOnly {
				seg.Tooltip(it.Label)
			}
			seg.Children(func() {
				ui.Show(func() bool { return selected.Get() == it.ID }, func() {
					ui.Box().Style(segmentThumb, s.Radius(r), slide)
				})
				ui.Row().BaseStyle(face).Children(func() {
					if it.Icon != "" {
						ui.Icon(icon.Must(it.Icon)).Style(small)
					}
					if !iconOnly {
						ui.Text(it.Label).Style(single)
					}
				})
			})
		})
	}).Label(label).BaseStyle(segmentTrack).Style(trackLook, s.Radius(kit.Radius(1)))
}

// Segments is a segmented control whose thumb slides.
func Segments[V ui.ListValue[string]](label string, labels V, selected *ui.Signal[string]) ui.Element {
	read := kit.List[string](labels)
	if read == nil {
		return segmentControl("Segments", label, nil, selected, false)
	}
	return segmentControl("Segments", label, func() []SegmentItem {
		now := read()
		items := make([]SegmentItem, len(now))
		for i, l := range now {
			items[i] = SegmentItem{ID: l, Label: l}
		}
		return items
	}, selected, false)
}
