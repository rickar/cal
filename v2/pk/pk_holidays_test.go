// (c) Rick Arnold. Licensed under the BSD license (see LICENSE).

package pk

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
		{KashmirSolidarityDay, 1989, time.Time{}, time.Time{}},
		{KashmirSolidarityDay, 1990, d(1990, 2, 5), d(1990, 2, 5)},
		{KashmirSolidarityDay, 2023, d(2023, 2, 5), d(2023, 2, 5)}, // Sunday, not moved
		{KashmirSolidarityDay, 2026, d(2026, 2, 5), d(2026, 2, 5)},

		{PakistanDay, 1955, time.Time{}, time.Time{}},
		{PakistanDay, 1956, d(1956, 3, 23), d(1956, 3, 23)},
		{PakistanDay, 2025, d(2025, 3, 23), d(2025, 3, 23)}, // Sunday, not moved
		{PakistanDay, 2026, d(2026, 3, 23), d(2026, 3, 23)},

		{LabourDay, 1971, time.Time{}, time.Time{}},
		{LabourDay, 1972, d(1972, 5, 1), d(1972, 5, 1)},
		{LabourDay, 2026, d(2026, 5, 1), d(2026, 5, 1)},

		{YoumETakbeer, 2023, time.Time{}, time.Time{}},
		{YoumETakbeer, 2024, d(2024, 5, 28), d(2024, 5, 28)},
		{YoumETakbeer, 2026, d(2026, 5, 28), d(2026, 5, 28)},

		{IndependenceDay, 1947, time.Time{}, time.Time{}},
		{IndependenceDay, 1948, d(1948, 8, 14), d(1948, 8, 14)},
		{IndependenceDay, 2027, d(2027, 8, 14), d(2027, 8, 14)}, // Saturday, not moved

		{IqbalDayOld, 2014, d(2014, 11, 9), d(2014, 11, 9)},
		{IqbalDayOld, 2015, time.Time{}, time.Time{}},
		{IqbalDay, 2021, time.Time{}, time.Time{}},
		{IqbalDay, 2022, d(2022, 11, 9), d(2022, 11, 9)},
		{IqbalDay, 2025, d(2025, 11, 9), d(2025, 11, 9)}, // Sunday, not moved

		{QuaidEAzamDay, 1948, d(1948, 12, 25), d(1948, 12, 25)},
		{QuaidEAzamDay, 2026, d(2026, 12, 25), d(2026, 12, 25)},

		{DayAfterChristmas, 2024, time.Time{}, time.Time{}},
		{DayAfterChristmas, 2025, d(2025, 12, 26), d(2025, 12, 26)},

		{BankHolidayJanuary, 2026, d(2026, 1, 1), d(2026, 1, 1)},
		{BankHolidayJuly, 2026, d(2026, 7, 1), d(2026, 7, 1)},
	}

	for _, test := range tests {
		gotAct, gotObs := test.h.Calc(test.y)
		if !gotAct.Equal(test.wantAct) || !gotObs.Equal(test.wantObs) {
			t.Errorf("%s %d: got actual: %s, observed: %s; want actual: %s, observed: %s", test.h.Name, test.y, gotAct, gotObs, test.wantAct, test.wantObs)
		}
	}
}

func TestIqbalDayNotListedFrom2015To2021(t *testing.T) {
	for y := 2015; y <= 2021; y++ {
		for _, h := range []*cal.Holiday{IqbalDayOld, IqbalDay} {
			if act, _ := h.Calc(y); !act.IsZero() {
				t.Errorf("%s %d: got %s, want none", h.Name, y, act)
			}
		}
	}
}
