package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// IconSegments is icon-only segments named by their labels.
func IconSegments[V ui.ListValue[SegmentItem]](label string, items V, selected *ui.Signal[string]) ui.Element {
	return segmentControl("IconSegments", label, kit.List[SegmentItem](items), selected, true)
}
