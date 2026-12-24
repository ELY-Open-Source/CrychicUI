package datetime

import (
	"slices"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
)

// parts are a date's day, month and year as choices.
type parts struct {
	date             *ui.Signal[time.Time]
	days             func() []string
	months, years    []string
	day, month, year *ui.Signal[string]
	sync             func()
}

// dateParts makes a date's parts, then the controls choosing them.
func dateParts(date *ui.Signal[time.Time], months [12]string, years []string, controls func(p parts)) {
	// The day goes first: shorter months drop its old one.
	day, syncDay := mirror(func() string { return strconv.Itoa(date.Get().Day()) })
	month, syncMonth := mirror(func() string { return months[date.Get().Month()-1] })
	year, syncYear := mirror(func() string { return strconv.Itoa(date.Get().Year()) })
	controls(parts{date, func() []string { return numbers(1, daysIn(date.Get())) }, months[:], years, day, month, year, func() {
		syncDay()
		syncMonth()
		syncYear()
	}})
}

// commit writes the chosen parts back, clamping the day.
func (p parts) commit(root ui.Element) {
	at := p.date.Peek()
	at = at.AddDate(0, 0, whole(p.day.Peek())-at.Day())
	set(root, p.date, withYearMonth(at, whole(p.year.Peek()), time.Month(slices.Index(p.months, p.month.Peek())+1)))
	p.sync()
}

// whole reads a number that numbers wrote.
func whole(text string) int {
	n, err := strconv.Atoi(text)
	if err != nil {
		panic(err)
	}
	return n
}
