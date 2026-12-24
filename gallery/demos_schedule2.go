package gallery

import (
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/schedule"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func demoResourceRows(log func(string)) {
	events := demoScheduleEvents()
	rooms := []schedule.Resource{
		{ID: "atlas", Name: "Atlas", Events: []schedule.Event{events[4], events[6]}},
		{ID: "borealis", Name: "Borealis", Events: []schedule.Event{{ID: "hiring", Title: "Hiring panel", Start: at(23, 9, 0), End: at(23, 11, 0), Tint: 3}}},
		{ID: "cosmos", Name: "Cosmos", Events: []schedule.Event{events[5], {ID: "board", Title: "Board prep", Start: at(23, 13, 0), End: at(23, 14, 30), Tint: 1}}},
		{ID: "dune", Name: "Dune", Events: nil},
	}
	ui.Column().Style(s.Width(520)).Children(func() { schedule.ResourceRows(rooms, schedule.ResourceRowsOptions{Title: "Rooms on Friday"}) })
}

func demoShifts(log func(string)) {
	shifts := []schedule.Shift{
		{ID: "ana", Name: "Ana Lima", Role: "Barista", Day: "Monday", Start: "06:30", End: "14:30"},
		{ID: "kai", Name: "Kai Moreno", Role: "Shift lead", Day: "Monday", Start: "12:00", End: "20:00"},
		{ID: "noor", Name: "Noor Haddad", Role: "Barista", Day: "Tuesday", Start: "06:30", End: "14:30"},
		{ID: "tom", Name: "Tom Becker", Role: "Kitchen", Day: "Tuesday", Start: "10:00", End: "18:00"},
	}
	ui.Column().Style(s.Width(400)).Children(func() { schedule.Shifts(shifts, schedule.ShiftsOptions{Title: "Harbor Cafe roster"}) })
}

func demoTimeOff(log func(string)) {
	requests := []schedule.TimeOffRequest{
		{ID: "maya", Name: "Maya Chen", Kind: "Vacation", Range: "Nov 2–6", Status: schedule.Pending},
		{ID: "daniel", Name: "Daniel Okafor", Kind: "Sick leave", Range: "Oct 21", Status: schedule.Approved},
		{ID: "priya", Name: "Priya Nair", Kind: "Conference", Range: "Nov 12–14", Status: schedule.Approved},
		{ID: "lucas", Name: "Lucas Martin", Kind: "Vacation", Range: "Dec 21–Jan 2", Status: schedule.Declined},
	}
	ui.Column().Style(s.Width(400)).Children(func() { schedule.TimeOff(requests, schedule.TimeOffOptions{}) })
}

func demoTimesheet(log func(string)) {
	ui.Column().Style(s.Width(400)).Children(func() {
		schedule.Timesheet([]float64{8, 7.5, 9.5, 8, 6.5, 0, 0}, schedule.TimesheetOptions{})
	})
}

func demoNextEvent(log func(string)) {
	e := demoScheduleEvent()
	e.Start = ui.Current().Now().Add(65 * time.Minute).Truncate(time.Minute)
	e.End = e.Start.Add(time.Hour)
	ui.Column().Style(s.Width(380)).Children(func() {
		schedule.NextEvent(func() schedule.Event { return e }, schedule.NextEventOptions{})
	})
}

func demoQuickEvent(log func(string)) {
	title, created := ui.NewSignal(""), ui.NewSignal(false)
	ui.Column().Style(s.Width(420)).Children(func() {
		o := schedule.QuickEventOptions{Placeholder: "Coffee with Maya on Friday at 3pm"}
		schedule.QuickEvent(title, created, o).OnChange(func() {
			log("title " + fmt.Sprint(utf8.RuneCountInString(title.Peek())) + " runes")
			if created.Peek() {
				log("created")
				title.Set("")
			}
		})
	})
}

func demoConflicts(log func(string)) {
	events := demoScheduleEvents()
	ui.Column().Style(s.Width(400)).Children(func() {
		schedule.Conflicts([]schedule.Event{events[4], events[5], events[6]}, schedule.ConflictsOptions{})
	})
}

func demoYearView(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() { schedule.YearView(2026, schedule.YearViewOptions{Now: fixedTime(at(23, 9, 0))}) })
}

func demoItinerary(log func(string)) {
	days := []schedule.TripDay{
		{ID: "1", Label: "Day 1", Date: "Fri, Nov 6", Stops: []schedule.Stop{
			{ID: "flight", Time: "08:40", Title: "Flight TP 1351 to Lisbon", Place: "Terminal 1", Icon: "plane"},
			{ID: "hotel", Time: "13:00", Title: "Check in at Casa do Rio", Place: "Rua das Flores 12", Icon: "bed-double"},
			{ID: "dinner", Time: "19:30", Title: "Dinner at Taberna Alfama", Place: "Alfama", Icon: "utensils"},
		}},
		{ID: "2", Label: "Day 2", Date: "Sat, Nov 7", Stops: []schedule.Stop{
			{ID: "tram", Time: "10:00", Title: "Tram 28 to Graça", Place: "Praça Martim Moniz", Icon: "tram-front"},
			{ID: "museum", Time: "14:30", Title: "MAAT museum", Place: "Belém", Icon: "landmark"},
		}},
	}
	ui.Column().Style(s.Width(420)).Children(func() { schedule.Itinerary(days) })
}

func demoClasses(log func(string)) {
	classes := []schedule.ClassSession{
		{ID: "calculus-mon", Name: "Calculus II", Day: "Mon", Start: "09:00", End: "10:30", Room: "B204"},
		{ID: "chemistry-mon", Name: "Organic Chemistry", Day: "Mon", Start: "13:00", End: "14:30", Room: "Lab 3"},
		{ID: "history-tue", Name: "Modern History", Day: "Tue", Start: "10:00", End: "11:30", Room: "A110"},
		{ID: "calculus-wed", Name: "Calculus II", Day: "Wed", Start: "09:00", End: "10:30", Room: "B204"},
		{ID: "data-thu", Name: "Data Structures", Day: "Thu", Start: "11:00", End: "12:30", Room: "C301"},
		{ID: "chemistry-fri", Name: "Organic Chemistry", Day: "Fri", Start: "13:00", End: "14:30", Room: "Lab 3"},
	}
	ui.Column().Style(s.Width(520)).Children(func() { schedule.Classes(classes, schedule.ClassesOptions{}) })
}

func demoWaitlist(log func(string)) {
	position := ui.NewSignal(7)
	ui.Column().Style(s.Width(360), s.Gap(8)).Children(func() {
		o := schedule.WaitlistOptions{Label: "Pottery class waitlist", Total: func() int { return 18 }}
		schedule.Waitlist(func() float64 { return float64(position.Get()) }, o)
		ui.Button("Someone left").Disabled(func() bool { return position.Get() == 1 }).OnClick(func() {
			position.Set(position.Peek() - 1)
			log(fmt.Sprintf("position %d", position.Peek()))
		})
	})
}

func demoSlotCalendar(log func(string)) {
	picked := ui.NewSignal("")
	counts := []int{4, 2, 0, 6, 1, 0, 0, 5, 3, 3, 0, 2, 0, 0}
	days := make([]schedule.SlotDay, len(counts))
	for i, n := range counts {
		date := at(19+i, 0, 0)
		days[i] = schedule.SlotDay{ID: date.Format("2006-01-02"), Date: date.Format("Mon 2"), Available: n}
	}
	ui.Column().Style(s.Width(520)).Children(func() {
		schedule.SlotCalendar(days, picked, schedule.SlotCalendarOptions{}).OnChange(func() {
			i := slices.IndexFunc(days, func(d schedule.SlotDay) bool { return d.ID == picked.Peek() })
			log("picked " + days[i].Date)
		})
	})
}

func demoDragCreate(log func(string)) {
	start, end, created := ui.NewSignal(at(23, 13, 0)), ui.NewSignal(at(23, 13, 0)), ui.NewSignal(false)
	ui.Column().Style(s.Width(360)).Children(func() {
		schedule.DragCreate(start, end, created, schedule.DragCreateOptions{}).OnChange(func() {
			log(fmt.Sprintf("created %d min", int(end.Peek().Sub(start.Peek()).Minutes())))
			created.Set(false)
		})
	})
}

func demoZoneCompare(log func(string)) {
	zones := []schedule.Zone{{ID: "sf", Name: "San Francisco", Offset: -7}, {ID: "ny", Name: "New York", Offset: -4}, {ID: "london", Name: "London", Offset: 1},
		{ID: "tokyo", Name: "Tokyo", Offset: 9}, {ID: "sydney", Name: "Sydney", Offset: 11}}
	ui.Column().Style(s.Width(420)).Children(func() { schedule.ZoneCompare(15, zones, schedule.ZoneCompareOptions{}) })
}

func demoFocusTime(log func(string)) {
	hour := func(h float64) float64 { return h / 24 }
	blocks := []schedule.FocusBlock{{Start: hour(9), End: hour(11)}, {Start: hour(13.5), End: hour(15)}, {Start: hour(16), End: hour(17)}}
	ui.Column().Style(s.Width(440)).Children(func() { schedule.FocusTime(blocks, schedule.FocusTimeOptions{}) })
}

func demoScheduleSend(log func(string)) {
	choice := ui.NewSignal(time.Time{})
	options := []time.Time{at(24, 8, 0), at(24, 13, 0), at(26, 9, 0), at(26, 19, 30)}
	ui.Column().Style(s.Width(360)).Children(func() {
		schedule.ScheduleSend(choice, options, schedule.ScheduleSendOptions{DateFormat: "Mon, Jan 2 · 15:04"}).
			OnChange(func() { log("scheduled " + choice.Peek().Format("Jan 2 15:04")) })
	})
}
