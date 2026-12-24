// (c) Rick Arnold. Licensed under the BSD license (see LICENSE).

// Package mx provides holiday definitions for Mexico.
package mx

import (
	"time"

	"github.com/rickar/cal/v2"
	"github.com/rickar/cal/v2/aa"
)

var (
	// Standard MX weekend substitution rules:
	//   Sundays move to Monday
	//   Saturdays move to Friday
	weekendAlt = []cal.AltDay{
		{Day: time.Sunday, Offset: 1},
		{Day: time.Saturday, Offset: -1},
	}

	// NewYear represents New Year's Day on 1-Jan
	NewYear = aa.NewYear.Clone(&cal.Holiday{Name: "New Year's Day", Type: cal.ObservancePublic, Observed: weekendAlt})

	// ConstitutionDay represents Constitution Day on 5-Feb, moved to the 1st
	// Monday in February from 2006
	ConstitutionDay = &cal.Holiday{
		Name:     "Constitution Day",
		Type:     cal.ObservancePublic,
		Month:    time.February,
		Day:      5,
		Weekday:  time.Monday,
		Offset:   1,
		Observed: weekendAlt,
		Func:     mondayFrom(2006),
	}

	// BenitoJuarezDay represents Benito Juárez's Birthday Day on 21-Mar, moved
	// to the 3rd Monday in March from 2007
	BenitoJuarezDay = &cal.Holiday{
		Name:     "Benito Juárez's Birthday",
		Type:     cal.ObservancePublic,
		Month:    time.March,
		Day:      21,
		Weekday:  time.Monday,
		Offset:   3,
		Observed: weekendAlt,
		Func:     mondayFrom(2007),
	}

	// LabourDay represents Labour Day on 1-May
	LabourDay = &cal.Holiday{
		Name:     "Labour Day",
		Type:     cal.ObservancePublic,
		Month:    time.May,
		Day:      1,
		Observed: weekendAlt,
		Func:     cal.CalcDayOfMonth,
	}

	// IndependenceDay represents Independence Day on 16-Sep
	IndependenceDay = &cal.Holiday{
		Name:     "Independence Day",
		Type:     cal.ObservancePublic,
		Month:    time.September,
		Day:      16,
		Observed: weekendAlt,
		Func:     cal.CalcDayOfMonth,
	}

	// RevolutionDay represents Revolution Day on 20-Nov, moved to the 3rd
	// Monday in November from 2006
	RevolutionDay = &cal.Holiday{
		Name:     "Revolution Day",
		Type:     cal.ObservancePublic,
		Month:    time.November,
		Day:      20,
		Weekday:  time.Monday,
		Offset:   3,
		Observed: weekendAlt,
		Func:     mondayFrom(2006),
	}

	// ChristmasDay represents Christmas Day on 25-Dec
	ChristmasDay = aa.ChristmasDay.Clone(&cal.Holiday{Name: "Christmas Day", Type: cal.ObservanceBank, Observed: weekendAlt})

	// Holidays provides a list of the standard national holidays
	Holidays = []*cal.Holiday{
		NewYear,
		ConstitutionDay,
		BenitoJuarezDay,
		LabourDay,
		IndependenceDay,
		RevolutionDay,
		ChristmasDay,
	}
)

// mondayFrom keeps a holiday on its Day before the given year and on its
// Offset'th Weekday from then on, as article 74 of the Ley Federal del Trabajo
// was reformed: https://dof.gob.mx/nota_detalle.php?codigo=2106591&fecha=17/01/2006
func mondayFrom(year int) cal.HolidayFn {
	return func(h *cal.Holiday, y int) time.Time {
		if y < year {
			return cal.CalcDayOfMonth(h, y)
		}
		return cal.CalcWeekdayOffset(h, y)
	}
}
