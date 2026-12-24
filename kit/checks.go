package kit

import (
	"reflect"

	"github.com/egoist/mygo/ui"
)

// needLive panics with text once e is gone.
func needLive(e ui.Element, text string) {
	if !e.Valid() {
		panic(text)
	}
}

// isNil finds a nil func, signal, memo or async.
func isNil(v any) bool {
	r := reflect.ValueOf(v)
	return (r.Kind() == reflect.Func || r.Kind() == reflect.Pointer) && r.IsNil()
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
