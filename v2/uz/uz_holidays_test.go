// (c) Rick Arnold. Licensed under the BSD license (see LICENSE).

package uz

import (
	"testing"
	"time"

	"github.com/rickar/cal/v2"
)

func d(y, m, d int) time.Time {
	return time.Date(y, time.Month(m), d, 0, 0, 0, 0, cal.DefaultLoc)
}

func TestHolidays(t *testing.T) {
	tests := []struct {
		h       *cal.Holiday
		y       int
		wantAct time.Time
		wantObs time.Time
	}{
		{NewYearOld, 2022, d(2022, 1, 1), d(2022, 1, 1)}, // Saturday, not moved
		{NewYearOld, 2023, d(2023, 1, 1), d(2023, 1, 1)}, // Sunday, before 30.04.2023
		{NewYearOld, 2024, time.Time{}, time.Time{}},

		{NewYear, 2023, time.Time{}, time.Time{}},
		{NewYear, 2024, d(2024, 1, 1), d(2024, 1, 1)},
		{NewYear, 2027, d(2027, 1, 1), d(2027, 1, 1)},
		{NewYear, 2028, d(2028, 1, 1), d(2028, 1, 3)}, // Saturday

		{WomensDayOld, 2020, d(2020, 3, 8), d(2020, 3, 8)}, // Sunday, not moved
		{WomensDayOld, 2023, d(2023, 3, 8), d(2023, 3, 8)},
		{WomensDayOld, 2024, time.Time{}, time.Time{}},

		{WomensDay, 2023, time.Time{}, time.Time{}},
		{WomensDay, 2024, d(2024, 3, 8), d(2024, 3, 8)},
		{WomensDay, 2025, d(2025, 3, 8), d(2025, 3, 10)}, // Saturday
		{WomensDay, 2026, d(2026, 3, 8), d(2026, 3, 9)},  // Sunday, PF-257

		{NavruzOld, 1990, time.Time{}, time.Time{}},
		{NavruzOld, 1991, d(1991, 3, 21), d(1991, 3, 21)},
		{NavruzOld, 2020, d(2020, 3, 21), d(2020, 3, 21)}, // Saturday, not moved
		{NavruzOld, 2021, d(2021, 3, 21), d(2021, 3, 21)}, // Sunday, not moved
		{NavruzOld, 2024, time.Time{}, time.Time{}},

		{Navruz, 2023, time.Time{}, time.Time{}},
		{Navruz, 2025, d(2025, 3, 21), d(2025, 3, 21)},
		{Navruz, 2026, d(2026, 3, 21), d(2026, 3, 23)}, // Saturday, PF-257
		{Navruz, 2027, d(2027, 3, 21), d(2027, 3, 22)}, // Sunday

		{VictoryDay, 1998, d(1998, 5, 9), d(1998, 5, 9)},
		{VictoryDay, 1999, time.Time{}, time.Time{}},

		{RemembranceDayOld, 1998, time.Time{}, time.Time{}},
		{RemembranceDayOld, 1999, d(1999, 5, 9), d(1999, 5, 9)},
		{RemembranceDayOld, 2021, d(2021, 5, 9), d(2021, 5, 9)}, // Sunday, not moved
		{RemembranceDayOld, 2023, time.Time{}, time.Time{}},

		{RemembranceDay, 2022, time.Time{}, time.Time{}},
		{RemembranceDay, 2023, d(2023, 5, 9), d(2023, 5, 9)},
		{RemembranceDay, 2026, d(2026, 5, 9), d(2026, 5, 11)}, // Saturday, PF-257
		{RemembranceDay, 2027, d(2027, 5, 9), d(2027, 5, 10)}, // Sunday

		{IndependenceDayOld, 1991, time.Time{}, time.Time{}},
		{IndependenceDayOld, 1992, d(1992, 9, 1), d(1992, 9, 1)},
		{IndependenceDayOld, 2019, d(2019, 9, 1), d(2019, 9, 1)}, // Sunday, not moved
		{IndependenceDayOld, 2023, time.Time{}, time.Time{}},

		{IndependenceDay, 2022, time.Time{}, time.Time{}},
		{IndependenceDay, 2024, d(2024, 9, 1), d(2024, 9, 2)}, // Sunday, PF-213
		{IndependenceDay, 2025, d(2025, 9, 1), d(2025, 9, 1)},
		{IndependenceDay, 2029, d(2029, 9, 1), d(2029, 9, 3)}, // Saturday

		{TeachersDayOld, 1996, time.Time{}, time.Time{}},
		{TeachersDayOld, 1997, d(1997, 10, 1), d(1997, 10, 1)},
		{TeachersDayOld, 2022, d(2022, 10, 1), d(2022, 10, 1)}, // Saturday, not moved
		{TeachersDayOld, 2023, time.Time{}, time.Time{}},

		{TeachersDay, 2022, time.Time{}, time.Time{}},
		{TeachersDay, 2023, d(2023, 10, 1), d(2023, 10, 2)}, // Sunday
		{TeachersDay, 2025, d(2025, 10, 1), d(2025, 10, 1)},

		{ConstitutionDayOld, 1992, time.Time{}, time.Time{}},
		{ConstitutionDayOld, 1993, d(1993, 12, 8), d(1993, 12, 8)},
		{ConstitutionDayOld, 2019, d(2019, 12, 8), d(2019, 12, 8)}, // Sunday, not moved
		{ConstitutionDayOld, 2023, time.Time{}, time.Time{}},

		{ConstitutionDay, 2022, time.Time{}, time.Time{}},
		{ConstitutionDay, 2024, d(2024, 12, 8), d(2024, 12, 9)}, // Sunday, PF-213
		{ConstitutionDay, 2025, d(2025, 12, 8), d(2025, 12, 8)},
		{ConstitutionDay, 2029, d(2029, 12, 8), d(2029, 12, 10)}, // Saturday
	}

	for _, test := range tests {
		gotAct, gotObs := test.h.Calc(test.y)
		if !gotAct.Equal(test.wantAct) {
			t.Errorf("%s %d: got actual: %s, want: %s", test.h.Name, test.y, gotAct.String(), test.wantAct.String())
		}
		if !gotObs.Equal(test.wantObs) {
			t.Errorf("%s %d: got observed: %s, want: %s", test.h.Name, test.y, gotObs.String(), test.wantObs.String())
		}
	}
}

func TestCalendar(t *testing.T) {
	c := cal.NewBusinessCalendar()
	c.AddHoliday(Holidays...)

	// The holidays of Article 208 in 2026 without the two Eids. Presidential
	// decree PF-257 of 24.12.2025 confirms the moved days off: 9 March,
	// 23 March and 11 May.
	wantAct := []time.Time{
		d(2026, 1, 1),
		d(2026, 3, 8),
		d(2026, 3, 21),
		d(2026, 5, 9),
		d(2026, 9, 1),
		d(2026, 10, 1),
		d(2026, 12, 8),
	}
	wantObs := []time.Time{
		d(2026, 1, 1),
		d(2026, 3, 9),
		d(2026, 3, 23),
		d(2026, 5, 11),
		d(2026, 9, 1),
		d(2026, 10, 1),
		d(2026, 12, 8),
	}

	var gotAct, gotObs []time.Time
	for day := d(2026, 1, 1); day.Year() == 2026; day = day.AddDate(0, 0, 1) {
		act, obs, _ := c.IsHoliday(day)
		if act {
			gotAct = append(gotAct, day)
		}
		if obs {
			gotObs = append(gotObs, day)
		}
	}
	check := func(kind string, got, want []time.Time) {
		if len(got) != len(want) {
			t.Fatalf("%s: got %d days in 2026, want %d: %v", kind, len(got), len(want), got)
		}
		for i := range want {
			if !got[i].Equal(want[i]) {
				t.Errorf("%s: got %s, want %s", kind, got[i].Format("2006-01-02"), want[i].Format("2006-01-02"))
			}
		}
	}
	check("actual", gotAct, wantAct)
	check("observed", gotObs, wantObs)

	for _, h := range Holidays {
		if h.Type != cal.ObservancePublic {
			t.Errorf("%s: got type %d, want %d", h.Name, h.Type, cal.ObservancePublic)
		}
	}
}
