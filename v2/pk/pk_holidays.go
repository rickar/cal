// (c) Rick Arnold. Licensed under the BSD license (see LICENSE).

// Package pk provides holiday definitions for Pakistan.
//
// Public holidays are listed each year in a notification of the Cabinet
// Division. Holidays falling on a weekend are not moved.
//
// Iqbal Day was removed from the list in 2015 and restored in 2022, and
// Youm-e-Takbeer was added in 2024. 26 December is a holiday for Christian
// employees only, listed since 2025.
//
// Banks are closed to the public on 1 January and 1 July for their annual and
// half-yearly closing.
//
// Eid ul-Fitr, Eid ul-Adha, Ashura (9 and 10 Muharram) and Eid Milad-un-Nabi
// are public holidays too, but are not included: they follow the Islamic
// calendar, and the government announces their dates each year after the
// moon sighting. The 1 Ramadan bank holiday is not included for the same
// reason.
package pk

import (
	"time"

	"github.com/rickar/cal/v2"
	"github.com/rickar/cal/v2/aa"
)

var (
	// KashmirSolidarityDay represents Kashmir Solidarity Day on 5-Feb, a public
	// holiday since 1990
	KashmirSolidarityDay = &cal.Holiday{
		Name:      "یوم یکجہتی کشمیر",
		Type:      cal.ObservancePublic,
		Month:     time.February,
		Day:       5,
		Func:      cal.CalcDayOfMonth,
		StartYear: 1990,
	}

	// PakistanDay represents Pakistan Day on 23-Mar, a public holiday since 1956
	PakistanDay = &cal.Holiday{
		Name:      "یوم پاکستان",
		Type:      cal.ObservancePublic,
		Month:     time.March,
		Day:       23,
		Func:      cal.CalcDayOfMonth,
		StartYear: 1956,
	}

	// LabourDay represents Labour Day on 1-May, a public holiday since 1972
	LabourDay = aa.WorkersDay.Clone(&cal.Holiday{
		Name:      "یوم مزدور",
		Type:      cal.ObservancePublic,
		StartYear: 1972,
	})

	// YoumETakbeer represents Youm-e-Takbeer on 28-May, a public holiday since
	// 2024
	YoumETakbeer = &cal.Holiday{
		Name:      "یوم تکبیر",
		Type:      cal.ObservancePublic,
		Month:     time.May,
		Day:       28,
		Func:      cal.CalcDayOfMonth,
		StartYear: 2024,
	}

	// IndependenceDay represents Independence Day on 14-Aug
	IndependenceDay = &cal.Holiday{
		Name:      "یوم آزادی",
		Type:      cal.ObservancePublic,
		Month:     time.August,
		Day:       14,
		Func:      cal.CalcDayOfMonth,
		StartYear: 1948,
	}

	// IqbalDayOld represents Iqbal Day on 9-Nov, until it was removed from the
	// list in 2015
	IqbalDayOld = &cal.Holiday{
		Name:    "یوم اقبال",
		Type:    cal.ObservancePublic,
		Month:   time.November,
		Day:     9,
		Func:    cal.CalcDayOfMonth,
		EndYear: 2014,
	}

	// IqbalDay represents Iqbal Day on 9-Nov, restored in 2022
	IqbalDay = &cal.Holiday{
		Name:      "یوم اقبال",
		Type:      cal.ObservancePublic,
		Month:     time.November,
		Day:       9,
		Func:      cal.CalcDayOfMonth,
		StartYear: 2022,
	}

	// QuaidEAzamDay represents Quaid-e-Azam Day on 25-Dec
	QuaidEAzamDay = &cal.Holiday{
		Name:      "یوم قائداعظم",
		Type:      cal.ObservancePublic,
		Month:     time.December,
		Day:       25,
		Func:      cal.CalcDayOfMonth,
		StartYear: 1948,
	}

	// DayAfterChristmas represents the day after Christmas on 26-Dec, a holiday
	// for Christian employees only, since 2025
	DayAfterChristmas = &cal.Holiday{
		Name:      "کرسمس کے بعد کا دن",
		Type:      cal.ObservanceOther,
		Month:     time.December,
		Day:       26,
		Func:      cal.CalcDayOfMonth,
		StartYear: 2025,
	}

	// BankHolidayJanuary represents the bank holiday on 1-Jan, when banks are
	// closed to the public
	BankHolidayJanuary = aa.NewYear.Clone(&cal.Holiday{
		Name: "بینک تعطیل",
		Type: cal.ObservanceBank,
	})

	// BankHolidayJuly represents the bank holiday on 1-Jul, when banks are
	// closed to the public
	BankHolidayJuly = &cal.Holiday{
		Name:  "بینک تعطیل",
		Type:  cal.ObservanceBank,
		Month: time.July,
		Day:   1,
		Func:  cal.CalcDayOfMonth,
	}

	// Holidays provides a list of the standard national holidays
	Holidays = []*cal.Holiday{
		KashmirSolidarityDay,
		PakistanDay,
		LabourDay,
		YoumETakbeer,
		IndependenceDay,
		IqbalDayOld,
		IqbalDay,
		QuaidEAzamDay,
	}

	// ChristianHolidays provides a list of the holidays for Christian employees
	ChristianHolidays = []*cal.Holiday{
		DayAfterChristmas,
	}

	// BankHolidays provides a list of the days banks are closed to the public
	BankHolidays = []*cal.Holiday{
		BankHolidayJanuary,
		BankHolidayJuly,
	}
)
