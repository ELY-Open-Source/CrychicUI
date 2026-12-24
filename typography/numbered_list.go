package typography

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// NumberedList staggers numbered items into view.
func NumberedList[V ui.ListValue[Item]](items V) ui.Element {
	need("NumberedList", "", "items", items)
	return listed("NumberedList", kit.List[Item](items), func(at func() place[Item]) {
		kit.Muted(func() string { return strconv.Itoa(at().index+1) + "." })
	})
}
