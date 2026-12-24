package devtools

import (
	"testing"
	"time"
)

func TestSpanDetail(t *testing.T) {
	span := Span{ID: "s2", Name: "POST /orders", Service: "kiln-api", Duration: 128 * time.Millisecond, Error: true}
	attrs := []Attr{{"http.status_code", "502"}, {"db.system", "postgres"}}
	tt := open(t, func() { SpanDetail(fixed(span), attrs, SpanDetailOptions{}) }, 480, 400)
	shows(t, tt, "POST /orders", "kiln-api", "128 ms", "Error", "http.status_code", "502", "postgres")
	lacks(t, tt, "OK", "No attributes")
	span.Error = false
	tt = open(t, func() { SpanDetail(fixed(span), []Attr(nil), SpanDetailOptions{}) }, 480, 400)
	shows(t, tt, "OK", "No attributes")
	panics(t, `devtools: SpanDetail item "db.system" is blank or repeated`, func() {
		SpanDetail(fixed(span), []Attr{{"db.system", "a"}, {"db.system", "b"}}, SpanDetailOptions{})
	})
	panics(t, `devtools: SpanDetail "x" needs a name, service and duration`, func() {
		SpanDetail(fixed(Span{ID: "x", Service: "api"}), []Attr(nil), SpanDetailOptions{})
	})
}
