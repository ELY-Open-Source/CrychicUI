package chat

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Delivery is how far a message has gone.
type Delivery uint8

// Delivery states.
const (
	Sent Delivery = iota
	Delivered
	Read
	deliveryCount
)

// ReceiptOptions name the states.
type ReceiptOptions struct {
	Sent, Delivered, Read string
}

// Receipt shows sent, delivered and read checks; checks cross-fade.
func Receipt(state func() Delivery, o ReceiptOptions) ui.Element {
	need("Receipt", "state", state)
	now := valid(state, func(v Delivery) {
		if v >= deliveryCount {
			panic(fmt.Sprintf("chat: Receipt state %d unknown", v))
		}
	})
	def(&o.Sent, "Sent")
	def(&o.Delivered, "Delivered")
	def(&o.Read, "Read")
	name := func() string { return [...]string{o.Sent, o.Delivered, o.Read}[now.Get()] }
	root := ui.Box().Style(hugged, muted, snappy, s.When(func() bool { return now.Get() == Read }, accent)).
		Role(ui.RoleStatus).Label(name).Tooltip(name)
	return root.Children(func() {
		swapping(pick(func() bool { return now.Get() == Sent }, "check", "check-check"))
	})
}
