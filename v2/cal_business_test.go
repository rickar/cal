// (c) Rick Arnold. Licensed under the BSD license (see LICENSE).

package cal

import (
	"testing"
	"time"
)

func d(y, m, d int) time.Time {
	return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
}

func dt(y, m, d, h, min int) time.Time {
	return time.Date(y, time.Month(m), d, h, min, 0, 0, time.UTC)
}

func dts(y, m, d, h, min, sec int) time.Time {
	return time.Date(y, time.Month(m), d, h, min, sec, 0, time.UTC)
}

func TestNewBusinessCalendar(t *testing.T) {
	b := NewBusinessCalendar()
	if b.workday[time.Sunday] || !b.workday[time.Monday] || !b.workday[time.Tuesday] || !b.workday[time.Wednesday] ||
		!b.workday[time.Thursday] || !b.workday[time.Friday] || b.workday[time.Saturday] {
		t.Errorf("invalid work days: want M-F, got: %v", b.workday)
	}

	if b.workdayStart != 9*time.Hour || b.workdayEnd != 17*time.Hour {
		t.Errorf("invalid work hours; want 9am-5pm; got: %d, %d", b.workdayStart, b.workdayEnd)
	}
}

func TestSetWorkday(t *testing.T) {
	b := NewBusinessCalendar()
	b.SetWorkday(time.Saturday, true)
	b.SetWorkday(time.Wednesday, false)
	if !b.workday[time.Saturday] || b.workday[time.Wednesday] {
		t.Errorf("invalid work days: want Sat, Wed, got: %v", b.workday)
	}
}

func TestSetWorkHours(t *testing.T) {
	b := NewBusinessCalendar()
	b.SetWorkHours(8*time.Hour+30*time.Minute, 18*time.Hour+15*time.Minute)
	if b.workdayStart != 8*time.Hour+30*time.Minute || b.workdayEnd != 18*time.Hour+15*time.Minute {
		t.Errorf("invalid work hours; want 9am-5pm; got: %d, %d", b.workdayStart, b.workdayEnd)
	}

	b.SetWorkHours(6*time.Hour, 24*time.Hour)
	if b.workdayStart != 6*time.Hour || b.workdayEnd != 24*time.Hour {
		t.Errorf("invalid work hours; want 6am to end of day; got: %d, %d", b.workdayStart, b.workdayEnd)
	}
}

func TestIsWorkday(t *testing.T) {
	cal1 := NewBusinessCalendar()
	cal2 := NewBusinessCalendar()
	cal2.WorkdayFunc = func(date time.Time) bool {
		return date.Day() >= 1 && date.Day() <= 15
	}
	hol := &Holiday{
		Type:  ObservancePublic,
		Month: time.July,
		Day:   4,
		Observed: []AltDay{
			{Day: time.Saturday, Offset: -1},
			{Day: time.Sunday, Offset: 1},
		},
		Func: CalcDayOfMonth,
	}
	cal2.AddHoliday(hol)

	tests := []struct {
		c    *BusinessCalendar
		d    time.Time
		want bool
	}{
		{cal1, d(2020, 4, 1), true},
		{cal1, d(2020, 4, 3), true},
		{cal1, d(2020, 4, 4), false},
		{cal1, d(2020, 4, 5), false},
		{cal1, d(2020, 4, 6), true},

		{cal2, d(2020, 4, 1), true},
		{cal2, d(2020, 4, 3), true},
		{cal2, d(2020, 4, 4), true},
		{cal2, d(2020, 4, 16), false},
		{cal2, d(2020, 4, 30), false},

		{cal2, d(2015, 7, 3), false},
		{cal2, d(2015, 7, 4), true},
		{cal2, d(2016, 7, 3), true},
		{cal2, d(2016, 7, 4), false},
	}

	for i, test := range tests {
		got := test.c.IsWorkday(test.d)
		if got != test.want {
			t.Errorf("got: %t; want: %t (%d)", got, test.want, i)
		}
	}
}

func TestIsWorkTime(t *testing.T) {
	cal1 := NewBusinessCalendar()
	cal2 := NewBusinessCalendar()
	cal3 := NewBusinessCalendar()
	sameHour := NewBusinessCalendar()
	adjacentHours := NewBusinessCalendar()
	sameSecond := NewBusinessCalendar()
	cal2.WorkdayStartFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12, 30, 0, 0, time.UTC)
	}
	cal2.WorkdayEndFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12+6, 45, 0, 0, time.UTC)
	}
	cal3.SetWorkday(time.Thursday, true)
	cal3.SetWorkday(time.Friday, true)
	cal3.SetWorkHours(6*time.Hour, 24*time.Hour)
	sameHour.SetWorkHours(9*time.Hour+10*time.Minute, 9*time.Hour+50*time.Minute)
	adjacentHours.SetWorkHours(9*time.Hour+59*time.Minute, 10*time.Hour+time.Minute)
	sameSecond.WorkdayStartFunc = func(date time.Time) time.Time {
		return dt(2020, 4, 1, 9, 30).Add(100 * time.Millisecond)
	}
	sameSecond.WorkdayEndFunc = func(date time.Time) time.Time {
		return dt(2020, 4, 1, 9, 30).Add(900 * time.Millisecond)
	}

	tests := []struct {
		c    *BusinessCalendar
		d    time.Time
		want bool
	}{
		{cal1, dt(2020, 4, 1, 12, 00), true},
		{cal1, dt(2020, 4, 1, 0, 00), false},
		{cal1, dt(2020, 4, 1, 18, 00), false},
		{cal1, dt(2020, 4, 5, 12, 00), false},

		{cal2, dt(2020, 4, 1, 3, 00), true},
		{cal2, dt(2020, 4, 1, 0, 00), false},
		{cal2, dt(2020, 4, 1, 7, 00), true},
		{cal2, dt(2020, 4, 1, 7, 50), false},

		{cal3, dt(2023, 10, 19, 23, 59), true},
		{cal3, dt(2023, 10, 20, 0, 0), false},

		{sameHour, dts(2020, 4, 1, 9, 9, 59), false},
		{sameHour, dts(2020, 4, 1, 9, 10, 0), true},
		{sameHour, dts(2020, 4, 1, 9, 30, 0), true},
		{sameHour, dts(2020, 4, 1, 9, 50, 0), true},
		{sameHour, dts(2020, 4, 1, 9, 50, 1), false},

		{adjacentHours, dts(2020, 4, 1, 9, 58, 59), false},
		{adjacentHours, dts(2020, 4, 1, 9, 59, 0), true},
		{adjacentHours, dts(2020, 4, 1, 10, 1, 0), true},
		{adjacentHours, dts(2020, 4, 1, 10, 1, 1), false},

		{sameSecond, dts(2020, 4, 1, 9, 29, 59), false},
		{sameSecond, dt(2020, 4, 1, 9, 30).Add(500 * time.Millisecond), true},
		{sameSecond, dts(2020, 4, 1, 9, 30, 1), false},
	}

	for i, test := range tests {
		got := test.c.IsWorkTime(test.d)
		if got != test.want {
			t.Errorf("got: %t; want: %t (%d)", got, test.want, i)
		}
	}
}

func TestIsWorkTimeSeconds(t *testing.T) {
	cal := NewBusinessCalendar()
	cal.WorkdayStartFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12, 30, 30, 0, time.UTC)
	}
	cal.WorkdayEndFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12+6, 45, 30, 0, time.UTC)
	}

	tests := []struct {
		c    *BusinessCalendar
		d    time.Time
		want bool
	}{
		//Start boundary
		{cal, dts(2020, 4, 1, 1, 30, 29), false},
		{cal, dts(2020, 4, 1, 1, 30, 30), true},
		{cal, dts(2020, 4, 1, 1, 30, 31), true},

		//During day
		{cal, dts(2020, 4, 1, 5, 30, 31), true},

		//End boundary
		{cal, dts(2020, 4, 1, 7, 45, 29), true},
		{cal, dts(2020, 4, 1, 7, 45, 30), true},
		{cal, dts(2020, 4, 1, 7, 45, 31), false},
	}

	for i, test := range tests {
		got := test.c.IsWorkTime(test.d)
		if got != test.want {
			t.Errorf("got: %t; want: %t (%d)", got, test.want, i)
		}
	}
}

func TestWorkdaysRemain(t *testing.T) {
	c := NewBusinessCalendar()
	hol := &Holiday{
		Type:  ObservancePublic,
		Month: time.July,
		Day:   4,
		Observed: []AltDay{
			{Day: time.Saturday, Offset: -1},
			{Day: time.Sunday, Offset: 1},
		},
		Func: CalcDayOfMonth,
	}
	c.AddHoliday(hol)

	tests := []struct {
		t    time.Time
		want int
	}{
		{d(2020, 4, 1), 21},
		{d(2020, 4, 3), 19},
		{d(2020, 4, 4), 19},
		{d(2020, 4, 5), 19},
		{d(2020, 4, 6), 18},

		{d(2015, 7, 1), 21},
		{d(2015, 7, 2), 20},
		{d(2015, 7, 3), 20},
		{d(2015, 7, 4), 20},
		{d(2015, 7, 5), 20},
		{d(2015, 7, 6), 19},
	}

	for _, test := range tests {
		got := c.WorkdaysRemain(test.t)
		if got != test.want {
			t.Errorf("got: %d; want: %d (%s)", got, test.want, test.t)
		}
	}
}

func TestWorkdaysInMonth(t *testing.T) {
	c := NewBusinessCalendar()
	hol := &Holiday{
		Type:  ObservancePublic,
		Month: time.July,
		Day:   4,
		Observed: []AltDay{
			{Day: time.Saturday, Offset: -1},
			{Day: time.Sunday, Offset: 1},
		},
		Func: CalcDayOfMonth,
	}
	c.AddHoliday(hol)

	tests := []struct {
		y    int
		m    time.Month
		want int
	}{
		{2020, time.April, 22},
		{2020, time.May, 21},
		{2020, time.June, 22},
		{2020, time.July, 22},
		{2020, time.November, 21},
	}

	for _, test := range tests {
		got := c.WorkdaysInMonth(test.y, test.m)
		if got != test.want {
			t.Errorf("got: %d; want: %d (%d-%d)", got, test.want, test.y, test.m)
		}
	}
}

func TestWorkdaysInRange(t *testing.T) {
	c := NewBusinessCalendar()
	hol := &Holiday{
		Type:  ObservancePublic,
		Month: time.July,
		Day:   4,
		Observed: []AltDay{
			{Day: time.Saturday, Offset: -1},
			{Day: time.Sunday, Offset: 1},
		},
		Func: CalcDayOfMonth,
	}
	c.AddHoliday(hol)

	tests := []struct {
		f    time.Time
		t    time.Time
		want int
	}{
		{d(2015, 4, 1), d(2015, 4, 10), 8},
		{d(2015, 4, 1), d(2015, 4, 30), 22},
		{d(2015, 4, 1), d(2015, 5, 16), 33},
		{d(2015, 4, 1), d(2015, 4, 1), 1},
		{d(2015, 4, 4), d(2015, 4, 5), 0},
		{d(2015, 7, 1), d(2015, 7, 6), 3},
	}

	for _, test := range tests {
		got := c.WorkdaysInRange(test.f, test.t)
		if got != test.want {
			t.Errorf("got: %d; want: %d (%s-%s)", got, test.want, test.f, test.t)
		}
		if !test.f.Equal(test.t) {
			got = c.WorkdaysInRange(test.t, test.f)
			if got != -test.want {
				t.Errorf("got: %d; want: %d (%s-%s)", got, -test.want, test.t, test.f)
			}
		}
	}
}

func TestHolidaysInRange(t *testing.T) {
	c := NewBusinessCalendar()
	hol := &Holiday{
		Type:  ObservancePublic,
		Month: time.July,
		Day:   4,
		Observed: []AltDay{
			{Day: time.Saturday, Offset: -1},
			{Day: time.Sunday, Offset: 1},
		},
		Func: CalcDayOfMonth,
	}
	c.AddHoliday(hol)

	tests := []struct {
		f    time.Time
		t    time.Time
		want int
	}{
		{d(2015, 4, 4), d(2015, 4, 5), 0},
		{d(2015, 7, 1), d(2015, 7, 6), 1},
	}

	for _, test := range tests {
		got := c.HolidaysInRange(test.f, test.t)
		if got != test.want {
			t.Errorf("got: %d; want: %d (%s-%s)", got, test.want, test.f, test.t)
		}
		if !test.f.Equal(test.t) {
			got = c.HolidaysInRange(test.t, test.f)
			if got != -test.want {
				t.Errorf("got: %d; want: %d (%s-%s)", got, -test.want, test.t, test.f)
			}
		}
	}
}

func TestWorkdayN(t *testing.T) {
	c := NewBusinessCalendar()
	hol := &Holiday{
		Type:  ObservancePublic,
		Month: time.July,
		Day:   4,
		Observed: []AltDay{
			{Day: time.Saturday, Offset: -1},
			{Day: time.Sunday, Offset: 1},
		},
		Func: CalcDayOfMonth,
	}
	c.AddHoliday(hol)

	tests := []struct {
		y    int
		m    time.Month
		n    int
		want int
	}{
		{2016, time.January, 14, 20},
		{2016, time.January, -5, 25},
		{2016, time.January, -14, 12},
		{2016, time.February, 21, 29},
		{2016, time.February, 22, 0},
		{2016, time.February, -1, 29},
		{2016, time.February, 0, 0},
		{2016, time.July, 4, 7},
	}

	for _, test := range tests {
		got := c.WorkdayN(test.y, test.m, test.n)
		if got != test.want {
			t.Errorf("got: %d; want: %d (%d %d %d)", got, test.want, test.y, test.m, test.n)
		}
	}
}

func TestWorkdaysFrom(t *testing.T) {
	c := NewBusinessCalendar()
	hol := &Holiday{
		Type:  ObservancePublic,
		Month: time.July,
		Day:   4,
		Observed: []AltDay{
			{Day: time.Saturday, Offset: -1},
			{Day: time.Sunday, Offset: 1},
		},
		Func: CalcDayOfMonth,
	}
	c.AddHoliday(hol)

	tests := []struct {
		d    time.Time
		o    int
		want time.Time
	}{
		{d(2016, 1, 5), 0, d(2016, 1, 5)},
		{d(2016, 1, 5), 1, d(2016, 1, 6)},
		{d(2016, 1, 5), -1, d(2016, 1, 4)},
		{d(2016, 1, 15), 1, d(2016, 1, 18)},
		{d(2016, 1, 15), -12, d(2015, 12, 30)},

		{d(2016, 7, 1), 1, d(2016, 7, 5)},
		{d(2016, 7, 4), 1, d(2016, 7, 5)},
		{d(2016, 7, 4), -1, d(2016, 7, 1)},
		{d(2016, 1, 1), 366, d(2017, 5, 30)},
		{d(2016, 1, 1), -366, d(2014, 8, 6)},
	}

	for _, test := range tests {
		got := c.WorkdaysFrom(test.d, test.o)
		if got != test.want {
			t.Errorf("got: %s; want: %s (%s %d)", got, test.want, test.d, test.o)
		}
	}
}

func TestWorkingHours(t *testing.T) {
	cal1 := NewBusinessCalendar()
	cal2 := NewBusinessCalendar()
	cal2.WorkdayStartFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12, 30, 0, 0, time.UTC)
	}
	cal2.WorkdayEndFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12+6, 45, 0, 0, time.UTC)
	}

	tests := []struct {
		c    *BusinessCalendar
		d    time.Time
		want time.Duration
	}{
		{cal1, d(2020, 4, 1), 8 * time.Hour},
		{cal1, d(2020, 4, 5), 0 * time.Hour},

		{cal2, d(2020, 4, 1), 6*time.Hour + 15*time.Minute},
		{cal2, d(2020, 4, 6), 6*time.Hour + 15*time.Minute},
	}

	for i, test := range tests {
		got := test.c.WorkHours(test.d)
		if got != test.want {
			t.Errorf("got: %d; want: %d (%d)", got/time.Hour, test.want/time.Hour, i)
		}
	}
}

func TestWorkdayStart(t *testing.T) {
	cal1 := NewBusinessCalendar()
	cal2 := NewBusinessCalendar()
	cal2.WorkdayStartFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12, 30, 0, 0, time.UTC)
	}
	cal2.WorkdayEndFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12+6, 45, 0, 0, time.UTC)
	}

	tests := []struct {
		c    *BusinessCalendar
		d    time.Time
		want time.Time
	}{
		{cal1, d(2020, 4, 1), dt(2020, 4, 1, 9, 0)},
		{cal1, d(2020, 4, 5), time.Time{}},

		{cal2, d(2020, 4, 1), dt(2020, 4, 1, 1, 30)},
		{cal2, d(2020, 4, 6), dt(2020, 4, 6, 6, 30)},
	}

	for i, test := range tests {
		got := test.c.WorkdayStart(test.d)
		if got != test.want {
			t.Errorf("got: %s; want: %s (%d)", got, test.want, i)
		}
	}
}

func TestWorkdayEnd(t *testing.T) {
	cal1 := NewBusinessCalendar()
	cal2 := NewBusinessCalendar()
	cal2.WorkdayStartFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12, 30, 0, 0, time.UTC)
	}
	cal2.WorkdayEndFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12+6, 45, 0, 0, time.UTC)
	}

	tests := []struct {
		c    *BusinessCalendar
		d    time.Time
		want time.Time
	}{
		{cal1, d(2020, 4, 1), dt(2020, 4, 1, 17, 0)},
		{cal1, d(2020, 4, 5), time.Time{}},

		{cal2, d(2020, 4, 1), dt(2020, 4, 1, 7, 45)},
		{cal2, d(2020, 4, 6), dt(2020, 4, 6, 12, 45)},
	}

	for i, test := range tests {
		got := test.c.WorkdayEnd(test.d)
		if got != test.want {
			t.Errorf("got: %s; want: %s (%d)", got, test.want, i)
		}
	}
}

func TestWorkdayBoundariesDaylightSaving(t *testing.T) {
	tests := []struct {
		name string
		zone string
		date time.Time
	}{
		{"New York spring", "America/New_York", d(2024, 3, 10)},
		{"New York autumn", "America/New_York", d(2024, 11, 3)},
		{"Berlin spring", "Europe/Berlin", d(2024, 3, 31)},
		{"Berlin autumn", "Europe/Berlin", d(2024, 10, 27)},
		{"Lord Howe spring", "Australia/Lord_Howe", d(2024, 10, 6)},
		{"Lord Howe autumn", "Australia/Lord_Howe", d(2024, 4, 7)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			loc, err := time.LoadLocation(test.zone)
			if err != nil {
				t.Fatal(err)
			}
			year, month, day := test.date.Date()
			date := time.Date(year, month, day, 12, 0, 0, 0, loc)
			c := NewBusinessCalendar()
			c.SetWorkday(time.Sunday, true)
			c.SetWorkHours(9*time.Hour+30*time.Minute+15*time.Second+123*time.Nanosecond,
				17*time.Hour+45*time.Minute+20*time.Second+456*time.Nanosecond)
			wantStart := time.Date(year, month, day, 9, 30, 15, 123, loc)
			if got := c.WorkdayStart(date); got != wantStart {
				t.Errorf("WorkdayStart: got %s, want %s", got, wantStart)
			}
			wantEnd := time.Date(year, month, day, 17, 45, 20, 456, loc)
			if got := c.WorkdayEnd(date); got != wantEnd {
				t.Errorf("WorkdayEnd: got %s, want %s", got, wantEnd)
			}
			c.SetWorkHours(0, 24*time.Hour)
			wantEnd = time.Date(year, month, day+1, 0, 0, 0, 0, loc)
			if got := c.WorkdayEnd(date); got != wantEnd {
				t.Errorf("midnight WorkdayEnd: got %s, want %s", got, wantEnd)
			}
		})
	}
}

func TestNextWorkdayDaylightSaving(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	c := NewBusinessCalendar()
	c.SetWorkday(time.Sunday, true)
	for _, day := range []int{8, 9} {
		date := time.Date(2024, 3, day, 23, 30, 0, 0, loc)
		wantStart := time.Date(2024, 3, 10, 9, 0, 0, 0, loc)
		if got := c.NextWorkdayStart(date); got != wantStart {
			t.Errorf("NextWorkdayStart(%s): got %s, want %s", date, got, wantStart)
		}
		wantEnd := time.Date(2024, 3, 10, 17, 0, 0, 0, loc)
		if got := c.NextWorkdayEnd(date); got != wantEnd {
			t.Errorf("NextWorkdayEnd(%s): got %s, want %s", date, got, wantEnd)
		}
	}
}

func TestNextWorkdayStart(t *testing.T) {
	cal1 := NewBusinessCalendar()
	cal2 := NewBusinessCalendar()
	cal2.WorkdayStartFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12, 30, 0, 0, time.UTC)
	}
	cal2.WorkdayEndFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12+6, 45, 0, 0, time.UTC)
	}

	tests := []struct {
		c    *BusinessCalendar
		d    time.Time
		want time.Time
	}{
		{cal1, dt(2020, 4, 1, 6, 0), dt(2020, 4, 1, 9, 0)},
		{cal1, dt(2020, 4, 1, 20, 0), dt(2020, 4, 2, 9, 0)},
		{cal1, dt(2020, 4, 4, 12, 0), dt(2020, 4, 6, 9, 0)},
		{cal1, dt(2020, 4, 5, 12, 0), dt(2020, 4, 6, 9, 0)},

		{cal2, dt(2020, 4, 1, 3, 0), dt(2020, 4, 2, 2, 30)},
		{cal2, dt(2020, 4, 6, 8, 0), dt(2020, 4, 7, 7, 30)},
	}

	for i, test := range tests {
		got := test.c.NextWorkdayStart(test.d)
		if got != test.want {
			t.Errorf("got: %s; want: %s (%d)", got, test.want, i)
		}
	}
}

func TestNextWorkdayEnd(t *testing.T) {
	cal1 := NewBusinessCalendar()
	cal2 := NewBusinessCalendar()
	cal2.WorkdayStartFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12, 30, 0, 0, time.UTC)
	}
	cal2.WorkdayEndFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12+6, 45, 0, 0, time.UTC)
	}

	tests := []struct {
		c    *BusinessCalendar
		d    time.Time
		want time.Time
	}{
		{cal1, dt(2020, 4, 1, 6, 0), dt(2020, 4, 1, 17, 0)},
		{cal1, dt(2020, 4, 1, 20, 0), dt(2020, 4, 2, 17, 0)},
		{cal1, dt(2020, 4, 4, 12, 0), dt(2020, 4, 6, 17, 0)},
		{cal1, dt(2020, 4, 5, 12, 0), dt(2020, 4, 6, 17, 0)},

		{cal2, dt(2020, 4, 1, 3, 0), dt(2020, 4, 1, 7, 45)},
		{cal2, dt(2020, 4, 6, 8, 0), dt(2020, 4, 6, 12, 45)},
		{cal2, dt(2020, 4, 6, 22, 0), dt(2020, 4, 7, 13, 45)},
	}

	for i, test := range tests {
		got := test.c.NextWorkdayEnd(test.d)
		if got != test.want {
			t.Errorf("got: %s; want: %s (%d)", got, test.want, i)
		}
	}
}

func TestWorkHoursInRange(t *testing.T) {
	cal1 := NewBusinessCalendar()
	cal2 := NewBusinessCalendar()
	cal2.WorkdayStartFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12, 30, 0, 0, time.UTC)
	}
	cal2.WorkdayEndFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12+6, 45, 0, 0, time.UTC)
	}

	tests := []struct {
		c    *BusinessCalendar
		f    time.Time
		t    time.Time
		want time.Duration
	}{
		{cal1, dt(2020, 4, 1, 6, 0), dt(2020, 4, 1, 23, 0), 8 * time.Hour},
		{cal1, dt(2020, 4, 1, 18, 0), dt(2020, 4, 2, 12, 0), 3 * time.Hour},
		{cal1, dt(2020, 4, 1, 14, 0), dt(2020, 4, 1, 18, 0), 3 * time.Hour},
		{cal1, dt(2020, 4, 1, 9, 15), dt(2020, 4, 2, 12, 0), 10*time.Hour + 45*time.Minute},
		{cal1, dt(2020, 4, 4, 9, 0), dt(2020, 4, 6, 8, 0), 0 * time.Hour},

		{cal2, dt(2020, 4, 1, 1, 0), dt(2020, 4, 2, 5, 00), 8*time.Hour + 45*time.Minute},
		{cal2, dt(2020, 4, 13, 0, 0), dt(2020, 4, 18, 0, 0), 5*6*time.Hour + 5*15*time.Minute},
	}

	for i, test := range tests {
		got := test.c.WorkHoursInRange(test.f, test.t)
		if got != test.want {
			t.Errorf("got: %s; want: %s (%d)", got, test.want, i)
		}

		got = test.c.WorkHoursInRange(test.t, test.f)
		if got != test.want {
			t.Errorf("got: %s; want: %s (%d flipped)", got, test.want, i)
		}
	}
}

func TestAddWorkHours(t *testing.T) {
	cal1 := NewBusinessCalendar()
	cal2 := NewBusinessCalendar()
	cal2.WorkdayStartFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12, 30, 0, 0, time.UTC)
	}
	cal2.WorkdayEndFunc = func(date time.Time) time.Time {
		return time.Date(date.Year(), date.Month(), date.Day(), date.Day()%12+6, 45, 0, 0, time.UTC)
	}

	tests := []struct {
		c    *BusinessCalendar
		t    time.Time
		d    time.Duration
		want time.Time
	}{
		{cal1, dt(2020, 4, 1, 6, 0), 8 * time.Hour, dt(2020, 4, 1, 17, 0)},
		{cal1, dt(2020, 4, 1, 18, 0), 3 * time.Hour, dt(2020, 4, 2, 12, 0)},
		{cal1, dt(2020, 4, 1, 12, 0), 3*time.Hour + 20*time.Minute, dt(2020, 4, 1, 15, 20)},
		{cal1, dt(2020, 4, 1, 9, 15), 10*time.Hour + 45*time.Minute, dt(2020, 4, 2, 12, 0)},
		{cal1, dt(2020, 4, 4, 9, 0), 0 * time.Hour, dt(2020, 4, 4, 9, 0)},
		{cal1, dt(2020, 4, 4, 9, 0), 24 * time.Hour, dt(2020, 4, 8, 17, 0)},

		{cal2, dt(2020, 4, 1, 1, 0), 8*time.Hour + 45*time.Minute, dt(2020, 4, 2, 5, 00)},
		{cal2, dt(2020, 4, 13, 0, 0), 5*6*time.Hour + 5*15*time.Minute, dt(2020, 4, 17, 11, 45)},
	}

	for i, test := range tests {
		got := test.c.AddWorkHours(test.t, test.d)
		if got != test.want {
			t.Errorf("got: %s; want: %s (%d)", got, test.want, i)
		}
	}
}

func TestWorkHoursEndOfDay(t *testing.T) {
	monday := time.Date(2026, time.October, 26, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name             string
		start, end, want time.Duration
	}{
		{"full day", 0, 24 * time.Hour, 24 * time.Hour},
		{"out of bounds", 25 * time.Hour, 36 * time.Hour, 0 * time.Hour},
		{"afternoon", 9 * time.Hour, 24 * time.Hour, 15 * time.Hour},
		{"partial hour", 9*time.Hour + 30*time.Minute, 24 * time.Hour, 14*time.Hour + 30*time.Minute},
		{"standard", 9 * time.Hour, 17 * time.Hour, 8 * time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := NewBusinessCalendar()
			c.SetWorkHours(tc.start, tc.end)
			if got := c.WorkHours(monday); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
			if got := c.WorkHours(monday.AddDate(0, 0, -1)); got != 0 {
				t.Errorf("nonworking day: got %v", got)
			}
		})
	}
}

func TestRangeCountsMidnightDaylightSaving(t *testing.T) {
	// In these zones clocks jump from 00:00 to 01:00, so midnight does not
	// exist on the first day of daylight saving time.
	tests := []struct {
		name     string
		zone     string
		from     time.Time
		to       time.Time
		holiday  time.Time
		workdays int
	}{
		{"Santiago", "America/Santiago", d(2022, 9, 9), d(2022, 9, 12), d(2022, 9, 12), 2},
		{"Santiago one week", "America/Santiago", d(2022, 9, 5), d(2022, 9, 16), d(2022, 9, 16), 10},
		{"Beirut", "Asia/Beirut", d(2022, 3, 25), d(2022, 3, 28), d(2022, 3, 28), 2},
		{"Asuncion", "America/Asuncion", d(2023, 9, 29), d(2023, 10, 2), d(2023, 10, 2), 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			loc, err := time.LoadLocation(test.zone)
			if err != nil {
				t.Fatal(err)
			}
			at := func(date time.Time) time.Time {
				year, month, day := date.Date()
				return time.Date(year, month, day, 12, 0, 0, 0, loc)
			}
			from, to := at(test.from), at(test.to)

			c := NewBusinessCalendar()
			if got := c.WorkdaysInRange(from, to); got != test.workdays {
				t.Errorf("WorkdaysInRange: got %d, want %d", got, test.workdays)
			}
			if got := c.WorkdaysInRange(to, from); got != -test.workdays {
				t.Errorf("reverse WorkdaysInRange: got %d, want %d", got, -test.workdays)
			}

			c.AddHoliday(&Holiday{
				Type:  ObservancePublic,
				Month: test.holiday.Month(),
				Day:   test.holiday.Day(),
				Func:  CalcDayOfMonth,
			})
			if got := c.HolidaysInRange(from, to); got != 1 {
				t.Errorf("HolidaysInRange: got %d, want 1", got)
			}
			if got := c.HolidaysInRange(to, from); got != -1 {
				t.Errorf("reverse HolidaysInRange: got %d, want -1", got)
			}
		})
	}
}

func TestWorkHoursFractionalBoundaries(t *testing.T) {
	friday := time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)
	monday := friday.AddDate(0, 0, 3).Add(-8 * time.Hour)
	half := 500 * time.Millisecond
	c := NewBusinessCalendar()

	for _, test := range []struct {
		start, end time.Time
		want       time.Duration
	}{
		{friday.Add(half), friday.Add(time.Minute), 0},
		{friday.Add(-half), friday.Add(half), half},
		{friday.Add(half), monday.Add(time.Hour), time.Hour},
	} {
		if got := c.WorkHoursInRange(test.start, test.end); got != test.want {
			t.Errorf("WorkHoursInRange(%v, %v) = %v, want %v", test.start, test.end, got, test.want)
		}
		if got := c.WorkHoursInRange(test.end, test.start); got != test.want {
			t.Errorf("WorkHoursInRange(%v, %v) = %v, want %v", test.end, test.start, got, test.want)
		}
	}

	c.WorkdayStartFunc = func(d time.Time) time.Time {
		return time.Date(d.Year(), d.Month(), d.Day(), 9, 0, 0, int(half), d.Location())
	}
	if got := c.WorkHoursInRange(monday, monday.Add(time.Minute)); got != time.Minute-half {
		t.Errorf("WorkHoursInRange before opening = %v, want %v", got, time.Minute-half)
	}
	if got, want := c.AddWorkHours(monday, time.Minute), monday.Add(time.Minute+half); !got.Equal(want) {
		t.Errorf("AddWorkHours before opening = %v, want %v", got, want)
	}
}

func TestWorkHoursAtZeroTime(t *testing.T) {
	c := NewBusinessCalendar()
	c.SetWorkHours(0, 24*time.Hour)
	start := time.Time{}.Add(time.Hour)
	end := start.Add(time.Hour)
	if got := c.WorkHoursInRange(start, end); got != time.Hour {
		t.Errorf("WorkHoursInRange = %v, want %v", got, time.Hour)
	}
	if got := c.AddWorkHours(start, time.Hour); !got.Equal(end) {
		t.Errorf("AddWorkHours = %v, want %v", got, end)
	}
}
