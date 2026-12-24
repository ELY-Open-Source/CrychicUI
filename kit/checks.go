package kit

import (
	"fmt"
	"reflect"

	"github.com/egoist/mygo/ui"
)

// needLive panics with text once e is gone.
func needLive(e ui.Element, text string) {
	if !e.Valid() {
		panic(text)
	}
}

// IsNil finds a nil func, signal, memo or async.
func IsNil(v any) bool {
	r := reflect.ValueOf(v)
	return (r.Kind() == reflect.Func || r.Kind() == reflect.Pointer) && r.IsNil()
}

// List reads any list value; nil if it is nil.
func List[T any, V ui.ListValue[T]](list V) func() []T {
	if IsNil(list) {
		return nil
	}
	switch x := any(list).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	}
	return any(list).(ui.Reader[[]T]).Get
}

// Unique panics on twins and on keys no lookup finds.
func Unique[T any, K comparable](items []T, key func(T) K, name string) {
	if key == nil {
		panic(name + " requires non-nil key")
	}
	seen := make(map[any]bool, len(items))
	for _, it := range items {
		k := key(it)
		id := any(k)
		// On a slice in an any, != itself would panic.
		if v := reflect.ValueOf(id); v.IsValid() && !v.Comparable() || id != any(k) {
			panic(fmt.Sprintf("%s invalid key %v (key must equal itself)", name, k))
		}
		if seen[id] {
			panic(fmt.Sprintf("%s duplicate key %v (keys must be unique)", name, k))
		}
		seen[id] = true
	}
}

// current reads text untracked, to label a panic.
func current[V ui.StringValue](text V) string {
	switch x := any(text).(type) {
	case func() string:
		return ui.Untrack(x)
	case ui.Reader[string]:
		return x.Peek()
	}
	return reflect.ValueOf(text).String()
}
