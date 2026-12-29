// Licensed under the BSD license (see LICENSE).

package cal_test

import (
	"fmt"
	"time"

	cal "github.com/rickar/cal/v2"
)

// A second holiday adds a bridge day without moving the original day off.
func ExampleHoliday_bridgeDay() {
	holiday := &cal.Holiday{
		Name:   "Founders' Day",
		Month:  time.June,
		Day:    16,
		Except: []int{2026},
		Func:   cal.CalcDayOfMonth,
	}
	bridge := &cal.Holiday{
		Name: "Bridge day",
		Func: func(_ *cal.Holiday, year int) time.Time {
			actual, _ := holiday.Calc(year)
			if actual.IsZero() {
				return time.Time{}
			}
			switch actual.Weekday() {
			case time.Tuesday:
				return actual.AddDate(0, 0, -1)
			case time.Thursday:
				return actual.AddDate(0, 0, 1)
			}
			return time.Time{}
		},
	}

	c := cal.NewBusinessCalendar()
	c.AddHoliday(holiday, bridge)

	// June 15, 16 and 17 are weekdays in each of these years.
	for _, year := range []int{2020, 2021, 2022, 2026} {
		var daysOff []time.Weekday
		for day := 15; day <= 17; day++ {
			date := time.Date(year, time.June, day, 0, 0, 0, 0, cal.DefaultLoc)
			if !c.IsWorkday(date) {
				daysOff = append(daysOff, date.Weekday())
			}
		}
		fmt.Println(year, daysOff)
	}
	// Output:
	// 2020 [Monday Tuesday]
	// 2021 [Wednesday]
	// 2022 [Thursday Friday]
	// 2026 []
}
