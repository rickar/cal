// (c) Rick Arnold. Licensed under the BSD license (see LICENSE).

// Package uz provides holiday definitions for Uzbekistan.
//
// Non-working holidays are listed in Article 208 of the Labour Code of
// 28.10.2022, in force since 30.04.2023, and before that in Article 131 of the
// Labour Code of 21.12.1995.
//
// Since 30.04.2023, a day off that falls on a holiday moves to the next working
// day (Article 208). On the five-day working week, Saturday and Sunday are days
// off, so a holiday on a Saturday is observed on the following Monday and one on
// a Sunday on the following day. The 1995 Code had no such rule. Holidays whose
// rule changed are split into an Old variant and a current one.
//
// The first days of Eid al-Fitr (Roʻza hayit) and Eid al-Adha (Qurbon hayit)
// are non-working holidays too, but are not included: they follow the Islamic
// calendar, and a resolution of the President sets their date each year,
// usually a few days before. As a result, an observed day off that lands on an
// Eid is not moved again: in 2032 Navruz falls on Sunday 21 March and Eid
// al-Adha on Monday 22 March, so the actual day off is Tuesday 23 March. Days off
// that a decree of the President moves to other dates (Article 208, part 3) are
// not included either.
package uz

import (
	"time"

	"github.com/rickar/cal/v2"
	"github.com/rickar/cal/v2/aa"
)

var (
	// Weekend substitution rules since 30.04.2023:
	//   Saturdays move to Monday
	//   Sundays move to Monday
	weekendAlt = []cal.AltDay{
		{Day: time.Saturday, Offset: 2},
		{Day: time.Sunday, Offset: 1},
	}

	// NewYearOld represents New Year's Day on 1-Jan, not moved until 2023
	NewYearOld = aa.NewYear.Clone(&cal.Holiday{
		Name:    "Yangi yil",
		Type:    cal.ObservancePublic,
		EndYear: 2023,
	})

	// NewYear represents New Year's Day on 1-Jan, moved off weekends from 2024
	NewYear = aa.NewYear.Clone(&cal.Holiday{
		Name:      "Yangi yil",
		Type:      cal.ObservancePublic,
		StartYear: 2024,
		Observed:  weekendAlt,
	})

	// WomensDayOld represents Women's Day on 8-Mar, not moved until 2023
	WomensDayOld = &cal.Holiday{
		Name:    "Xotin-qizlar kuni",
		Type:    cal.ObservancePublic,
		Month:   time.March,
		Day:     8,
		Func:    cal.CalcDayOfMonth,
		EndYear: 2023,
	}

	// WomensDay represents Women's Day on 8-Mar, moved off weekends from 2024
	WomensDay = &cal.Holiday{
		Name:      "Xotin-qizlar kuni",
		Type:      cal.ObservancePublic,
		Month:     time.March,
		Day:       8,
		Func:      cal.CalcDayOfMonth,
		StartYear: 2024,
		Observed:  weekendAlt,
	}

	// NavruzOld represents Navruz on 21-Mar, a day off since 1991 (UP-143),
	// not moved until 2023
	NavruzOld = &cal.Holiday{
		Name:      "Navroʻz bayrami",
		Type:      cal.ObservancePublic,
		Month:     time.March,
		Day:       21,
		Func:      cal.CalcDayOfMonth,
		StartYear: 1991,
		EndYear:   2023,
	}

	// Navruz represents Navruz on 21-Mar, moved off weekends from 2024
	Navruz = &cal.Holiday{
		Name:      "Navroʻz bayrami",
		Type:      cal.ObservancePublic,
		Month:     time.March,
		Day:       21,
		Func:      cal.CalcDayOfMonth,
		StartYear: 2024,
		Observed:  weekendAlt,
	}

	// VictoryDay represents Victory Day on 9-May, renamed in 1999
	VictoryDay = &cal.Holiday{
		Name:    "Gʻalaba kuni",
		Type:    cal.ObservancePublic,
		Month:   time.May,
		Day:     9,
		Func:    cal.CalcDayOfMonth,
		EndYear: 1998,
	}

	// RemembranceDayOld represents the Day of Remembrance and Honour on 9-May,
	// not moved until 2022
	RemembranceDayOld = &cal.Holiday{
		Name:      "Xotira va qadrlash kuni",
		Type:      cal.ObservancePublic,
		Month:     time.May,
		Day:       9,
		Func:      cal.CalcDayOfMonth,
		StartYear: 1999,
		EndYear:   2022,
	}

	// RemembranceDay represents the Day of Remembrance and Honour on 9-May,
	// moved off weekends from 2023
	RemembranceDay = &cal.Holiday{
		Name:      "Xotira va qadrlash kuni",
		Type:      cal.ObservancePublic,
		Month:     time.May,
		Day:       9,
		Func:      cal.CalcDayOfMonth,
		StartYear: 2023,
		Observed:  weekendAlt,
	}

	// IndependenceDayOld represents Independence Day on 1-Sep, from 1992 and
	// not moved until 2022
	IndependenceDayOld = &cal.Holiday{
		Name:      "Mustaqillik kuni",
		Type:      cal.ObservancePublic,
		Month:     time.September,
		Day:       1,
		Func:      cal.CalcDayOfMonth,
		StartYear: 1992,
		EndYear:   2022,
	}

	// IndependenceDay represents Independence Day on 1-Sep, moved off weekends
	// from 2023
	IndependenceDay = &cal.Holiday{
		Name:      "Mustaqillik kuni",
		Type:      cal.ObservancePublic,
		Month:     time.September,
		Day:       1,
		Func:      cal.CalcDayOfMonth,
		StartYear: 2023,
		Observed:  weekendAlt,
	}

	// TeachersDayOld represents Teachers' and Mentors' Day on 1-Oct, from 1997
	// and not moved until 2022
	TeachersDayOld = &cal.Holiday{
		Name:      "Oʻqituvchi va murabbiylar kuni",
		Type:      cal.ObservancePublic,
		Month:     time.October,
		Day:       1,
		Func:      cal.CalcDayOfMonth,
		StartYear: 1997,
		EndYear:   2022,
	}

	// TeachersDay represents Teachers' and Mentors' Day on 1-Oct, moved off
	// weekends from 2023
	TeachersDay = &cal.Holiday{
		Name:      "Oʻqituvchi va murabbiylar kuni",
		Type:      cal.ObservancePublic,
		Month:     time.October,
		Day:       1,
		Func:      cal.CalcDayOfMonth,
		StartYear: 2023,
		Observed:  weekendAlt,
	}

	// ConstitutionDayOld represents Constitution Day on 8-Dec, from 1993 and
	// not moved until 2022
	ConstitutionDayOld = &cal.Holiday{
		Name:      "Oʻzbekiston Respublikasi Konstitutsiyasi kuni",
		Type:      cal.ObservancePublic,
		Month:     time.December,
		Day:       8,
		Func:      cal.CalcDayOfMonth,
		StartYear: 1993,
		EndYear:   2022,
	}

	// ConstitutionDay represents Constitution Day on 8-Dec, moved off weekends
	// from 2023
	ConstitutionDay = &cal.Holiday{
		Name:      "Oʻzbekiston Respublikasi Konstitutsiyasi kuni",
		Type:      cal.ObservancePublic,
		Month:     time.December,
		Day:       8,
		Func:      cal.CalcDayOfMonth,
		StartYear: 2023,
		Observed:  weekendAlt,
	}

	// Holidays provides a list of the standard national holidays
	Holidays = []*cal.Holiday{
		NewYearOld,
		NewYear,
		WomensDayOld,
		WomensDay,
		NavruzOld,
		Navruz,
		VictoryDay,
		RemembranceDayOld,
		RemembranceDay,
		IndependenceDayOld,
		IndependenceDay,
		TeachersDayOld,
		TeachersDay,
		ConstitutionDayOld,
		ConstitutionDay,
	}
)
