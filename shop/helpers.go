// Package shop holds storefront components.
package shop

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// Product is one sellable product.
type Product struct {
	ID, Name, Brand string
	Price           float64
	// OldPrice is the price before a sale, 0 without one.
	OldPrice float64
	Stock    int
	Image    *ui.Bitmap
	// Rating is the mean of Reviews ratings, 0 with none.
	Rating  float64
	Reviews int
}

// CartItem is a product and its quantity.
type CartItem struct {
	Product  Product
	Quantity int
}

func productID(p Product) string { return p.ID }

func cartID(it CartItem) string { return it.Product.ID }

func (it CartItem) sum() float64 { return it.Product.Price * float64(it.Quantity) }

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func always[T any](v T) func() T { return func() T { return v } }

// pick follows on with one of two values.
func pick[T any](on func() bool, yes, no T) func() T {
	return func() T {
		if on() {
			return yes
		}
		return no
	}
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// num reads any number value; nil if it is nil.
func num[V ui.FloatValue](v V) func() float64 {
	if kit.IsNil(v) {
		return nil
	}
	switch x := any(v).(type) {
	case func() float64:
		return x
	case ui.Reader[float64]:
		return x.Get
	}
	r := reflect.ValueOf(v)
	if r.CanInt() {
		return always(float64(r.Int()))
	}
	return always(r.Float())
}

// str reads any string value; nil if it is nil.
func str[V ui.StringValue](v V) func() string {
	if kit.IsNil(v) {
		return nil
	}
	switch x := any(v).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	return always(reflect.ValueOf(v).String())
}

// valid follows read; check panics on a bad value.
func valid[T comparable](read func() T, check func(T)) func() T {
	return ui.NewMemo(func() T {
		v := read()
		check(v)
		return v
	}).Get
}

func validProduct(component string, p Product) {
	if p.Name == "" || p.Price < 0 || p.OldPrice != 0 && p.OldPrice < p.Price || !finite(p.Price) || !finite(p.OldPrice) || p.Stock < 0 ||
		!(p.Rating >= 0 && p.Rating <= 5) || p.Reviews < 0 || p.Rating > 0 && p.Reviews == 0 {
		panic(fmt.Sprintf("shop: %s product %q needs prices, stock and a rating in [0,5] with reviews", component, p.Name))
	}
}

// product follows one checked product.
func product(component string, read func() Product, check func(Product)) func() Product {
	if read == nil {
		validProduct(component, Product{})
	}
	return valid(read, func(p Product) {
		validProduct(component, p)
		check(p)
	})
}

// repeats reports whether another item has the same name.
func repeats[T any](all []T, i int, name func(T) string) bool {
	return slices.IndexFunc(all, func(o T) bool { return name(o) == name(all[i]) }) != i
}

// subset reports whether ids are unique and all offered.
func subset(ids, offered []string) bool {
	for i, id := range ids {
		if !slices.Contains(offered, id) || slices.Index(ids, id) != i {
			return false
		}
	}
	return true
}

func column[T, R any](list []T, of func(T) R) []R {
	out := make([]R, len(list))
	for i, it := range list {
		out[i] = of(it)
	}
	return out
}

// rows is a checked list whose rows go by ID.
type rows[T any] struct {
	all *ui.Memo[[]T]
	id  func(T) string
}

// listed checks read's list whenever it changes; name labels twins.
func listed[T any](read func() []T, id func(T) string, name string, check func([]T)) rows[T] {
	return rows[T]{ui.NewMemoFunc(func() []T {
		list := read()
		check(list)
		kit.Unique(list, id, name)
		return list
	}, nil), id}
}

// at is an ID's place now, -1 without one.
func (r rows[T]) at(id string) int {
	return slices.IndexFunc(r.all.Peek(), func(it T) bool { return r.id(it) == id })
}

// find follows the item with an ID.
func (r rows[T]) find(id string) (T, bool) {
	for _, it := range r.all.Get() {
		if r.id(it) == id {
			return it, true
		}
	}
	var none T
	return none, false
}

func (r rows[T]) count() int { return len(r.all.Get()) }

func (r rows[T]) none() bool { return len(r.all.Get()) == 0 }

// place follows an ID's place in the list.
func (r rows[T]) place(id string) func() int {
	return func() int {
		return slices.IndexFunc(r.all.Get(), func(it T) bool { return r.id(it) == id })
	}
}

// last follows whether an ID ends the list.
func (r rows[T]) last(id string) func() bool {
	return func() bool { return r.place(id)() == r.count()-1 }
}

// each keeps a row per ID; item follows the list.
func (r rows[T]) each(row func(id string, item func() T)) {
	ui.For(func() []string { return column(r.all.Get(), r.id) }, func(id string) string { return id }, func(id string) {
		var last T // for a row on its way out
		row(id, ui.NewMemoFunc(func() T {
			if it, ok := r.find(id); ok {
				last = it
			}
			return last
		}, nil).Get)
	})
}

// repaint paints e again as what get reads changes.
func repaint[T any](e ui.Element, get func() T) {
	ui.Effect(func() {
		get()
		e.Repaint()
	})
}

// pulse turns on for d after each start.
func pulse(d time.Duration) (on *ui.Signal[bool], start func()) {
	c, stop := ui.Current(), func() {}
	on = ui.NewSignal(false)
	ui.OnCleanup(func() { stop() })
	return on, func() {
		stop()
		on.Set(true)
		stop = c.After(d, func() { on.Set(false) })
	}
}

const (
	badMoney  = "shop: money needs a currency and nonnegative value"
	badSigned = "shop: money needs a currency and finite value"
)

func money(value func() float64, currency string) ui.Element {
	if currency == "" {
		panic(badMoney)
	}
	return typography.Money(func() float64 {
		v := value()
		if v < 0 || !finite(v) {
			panic(badMoney)
		}
		return v
	}, currency)
}

func signedMoney(value func() float64, currency string) ui.Element {
	if currency == "" {
		panic(badSigned)
	}
	return typography.Money(func() float64 {
		v := value()
		if !finite(v) {
			panic(badSigned)
		}
		return v
	}, currency)
}

// moneyText writes amounts in the current locale.
func moneyText(currency string) func(value float64) string {
	if currency == "" {
		panic(badMoney)
	}
	c := ui.Current()
	return func(value float64) string {
		if value < 0 || !finite(value) {
			panic(badMoney)
		}
		o := i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2}
		return currency + " " + i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), value, o)
	}
}

// toggle opens or closes root's popover; cue Open, Close.
func toggle(root ui.Element, component string, open *ui.Signal[bool]) func() {
	return func() {
		open.Set(!open.Peek())
		root.SetChanged()
		if open.Peek() {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
		kit.Log(component, "toggled", "open", open.Peek())
	}
}

// dismissed drives a popover and hears the user close it.
func dismissed(root ui.Element, component string, open *ui.Signal[bool]) *ui.Signal[bool] {
	shown := ui.NewSignal(open.Peek())
	ui.Watch(open.Get, func(on, _ bool) { shown.Set(on) })
	ui.Watch(shown.Get, func(on, _ bool) {
		if on || !open.Peek() {
			return
		}
		open.Set(false)
		root.SetChanged()
		sound.Play(sound.Close)
		kit.Log(component, "dismissed")
		// The caller refuses by setting open again.
		shown.Set(open.Peek())
	})
	return shown
}
