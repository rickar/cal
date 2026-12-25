// (c) Rick Arnold. Licensed under the BSD license (see LICENSE).

// Package cl provides holiday definitions for Chile.
//
// The list is complete from 2000, the year in which Ley 19.668 started to move
// some holidays to a Monday. The laws are published at
// https://www.bcn.cl/leychile.
//
// National Indigenous Peoples Day follows the winter solstice and is only
// calculated until 2099.
//
// Election days, census days and the holidays of a single region are not
// included.
package cl

import (
	"math"
	"time"

	"github.com/rickar/cal/v2"
	"github.com/rickar/cal/v2/aa"
)

var (
	// Ley 19.668 substitution rules:
	//   Tuesdays, Wednesdays and Thursdays move to the Monday before
	//   Fridays move to the Monday after
	mondayAlt = []cal.AltDay{
		{Day: time.Tuesday, Offset: -1},
		{Day: time.Wednesday, Offset: -2},
		{Day: time.Thursday, Offset: -3},
		{Day: time.Friday, Offset: 3},
	}

	// AñoNuevo represents New Year's Day on 1-Jan
	AñoNuevo = aa.NewYear.Clone(&cal.Holiday{Name: "Año Nuevo", Type: cal.ObservancePublic})

	// AñoNuevoAdicional represents the additional holiday on Monday 2-Jan when
	// New Year's Day falls on a Sunday (Ley 20.983)
	AñoNuevoAdicional = &cal.Holiday{
		Name:      "Feriado adicional de Año Nuevo",
		Type:      cal.ObservancePublic,
		StartYear: 2017,
		Month:     time.January,
		Day:       2,
		Func: func(h *cal.Holiday, year int) time.Time {
			date := cal.CalcDayOfMonth(h, year)
			if date.Weekday() != time.Monday {
				return time.Time{}
			}
			return date
		},
	}

	// ViernesSanto represents Good Friday on the Friday before Easter
	ViernesSanto = aa.GoodFriday.Clone(&cal.Holiday{Name: "Viernes Santo", Type: cal.ObservancePublic})

	// SabadoSanto represents Holy Saturday on the day before Easter
	SabadoSanto = &cal.Holiday{
		Name:   "Sábado Santo",
		Type:   cal.ObservancePublic,
		Offset: -1,
		Func:   cal.CalcEasterOffset,
	}

	// Trabajador represents Labour Day on 1-May
	Trabajador = aa.WorkersDay.Clone(&cal.Holiday{Name: "Día Nacional del Trabajo", Type: cal.ObservancePublic})

	// GloriasNavales represents Navy Day on 21-May
	GloriasNavales = &cal.Holiday{
		Name:  "Día de las Glorias Navales",
		Type:  cal.ObservancePublic,
		Month: time.May,
		Day:   21,
		Func:  cal.CalcDayOfMonth,
	}

	// CorpusChristi represents Corpus Christi, observed on the Monday before
	// (Ley 19.668) and replaced by VirgenDelCarmen in 2007 (Ley 20.148)
	CorpusChristi = aa.CorpusChristi.Clone(&cal.Holiday{
		Name:      "Corpus Christi",
		Type:      cal.ObservancePublic,
		StartYear: 2000,
		EndYear:   2006,
		Observed:  mondayAlt,
	})

	// PueblosIndigenas represents National Indigenous Peoples Day on the winter
	// solstice, 20-Jun or 21-Jun (Ley 21.357)
	PueblosIndigenas = &cal.Holiday{
		Name:      "Día Nacional de los Pueblos Indígenas",
		Type:      cal.ObservancePublic,
		StartYear: 2021,
		EndYear:   2099,
		Month:     time.June,
		Func: func(h *cal.Holiday, year int) time.Time {
			holiday := *h
			holiday.Day = calcWinterSolsticeDate(year)
			return cal.CalcDayOfMonth(&holiday, year)
		},
	}

	// SanPedroYSanPablo represents Saints Peter and Paul on 29-Jun, observed on
	// a Monday (Ley 19.668)
	SanPedroYSanPablo = &cal.Holiday{
		Name:      "San Pedro y San Pablo",
		Type:      cal.ObservancePublic,
		StartYear: 2000,
		Month:     time.June,
		Day:       29,
		Observed:  mondayAlt,
		Func:      cal.CalcDayOfMonth,
	}

	// VirgenDelCarmen represents Our Lady of Mount Carmel on 16-Jul (Ley 20.148)
	VirgenDelCarmen = &cal.Holiday{
		Name:      "Día de la Virgen del Carmen",
		Type:      cal.ObservancePublic,
		StartYear: 2007,
		Month:     time.July,
		Day:       16,
		Func:      cal.CalcDayOfMonth,
	}

	// Asunción represents Assumption of Mary on 15-Aug
	Asunción = aa.AssumptionOfMary.Clone(&cal.Holiday{Name: "Asunción de la Virgen", Type: cal.ObservancePublic})

	// UnidadNacional represents National Unity Day on the first Monday in
	// September, abolished in 2002 (Ley 19.793)
	UnidadNacional = &cal.Holiday{
		Name:      "Día de la Unidad Nacional",
		Type:      cal.ObservancePublic,
		StartYear: 2000,
		EndYear:   2001,
		Month:     time.September,
		Weekday:   time.Monday,
		Offset:    1,
		Func:      cal.CalcWeekdayOffset,
	}

	// FiestasPatriasAdicional represents the additional holiday before or after
	// 18-Sep and 19-Sep:
	//   Monday 17-Sep when they fall on Tuesday and Wednesday (Ley 20.215)
	//   Friday 20-Sep when they fall on Wednesday and Thursday (Ley 20.215)
	//   Friday 17-Sep when they fall on Saturday and Sunday, since 2017 (Ley 20.983)
	FiestasPatriasAdicional = &cal.Holiday{
		Name:      "Feriado adicional de Fiestas Patrias",
		Type:      cal.ObservancePublic,
		StartYear: 2007,
		Month:     time.September,
		Day:       18,
		Func: func(h *cal.Holiday, year int) time.Time {
			date := cal.CalcDayOfMonth(h, year)
			switch day := date.Weekday(); {
			case day == time.Tuesday, day == time.Saturday && year >= 2017:
				return date.AddDate(0, 0, -1)
			case day == time.Wednesday:
				return date.AddDate(0, 0, 2)
			default:
				return time.Time{}
			}
		},
	}

	// FiestasPatrias2004 represents the additional holiday in 2004 only on
	// 17-Sep (Ley 19.973)
	FiestasPatrias2004 = &cal.Holiday{
		Name:      "Feriado adicional de Fiestas Patrias",
		Type:      cal.ObservancePublic,
		StartYear: 2004,
		EndYear:   2004,
		Month:     time.September,
		Day:       17,
		Func:      cal.CalcDayOfMonth,
	}

	// Bicentenario represents the first additional holiday of the Bicentennial
	// in 2010 only on 17-Sep (Ley 20.450)
	Bicentenario = &cal.Holiday{
		Name:      "Feriado del Bicentenario",
		Type:      cal.ObservancePublic,
		StartYear: 2010,
		EndYear:   2010,
		Month:     time.September,
		Day:       17,
		Func:      cal.CalcDayOfMonth,
	}

	// Bicentenario2 represents the second additional holiday of the Bicentennial
	// in 2010 only on 20-Sep (Ley 20.450)
	Bicentenario2 = &cal.Holiday{
		Name:      "Feriado del Bicentenario",
		Type:      cal.ObservancePublic,
		StartYear: 2010,
		EndYear:   2010,
		Month:     time.September,
		Day:       20,
		Func:      cal.CalcDayOfMonth,
	}

	// FiestasPatrias2022 represents the additional holiday in 2022 only on
	// 16-Sep (Ley 21.482)
	FiestasPatrias2022 = &cal.Holiday{
		Name:      "Feriado adicional de Fiestas Patrias",
		Type:      cal.ObservancePublic,
		StartYear: 2022,
		EndYear:   2022,
		Month:     time.September,
		Day:       16,
		Func:      cal.CalcDayOfMonth,
	}

	// IndependenciaNacional represents Independence Day on 18-Sep
	IndependenciaNacional = &cal.Holiday{
		Name:  "Independencia Nacional",
		Type:  cal.ObservancePublic,
		Month: time.September,
		Day:   18,
		Func:  cal.CalcDayOfMonth,
	}

	// GloriasDelEjercito represents Army Day on 19-Sep
	GloriasDelEjercito = &cal.Holiday{
		Name:  "Día de las Glorias del Ejército",
		Type:  cal.ObservancePublic,
		Month: time.September,
		Day:   19,
		Func:  cal.CalcDayOfMonth,
	}

	// EncuentroDeDosMundos represents Columbus Day on 12-Oct, observed on a
	// Monday (Ley 19.668)
	EncuentroDeDosMundos = &cal.Holiday{
		Name:      "Encuentro de Dos Mundos",
		Type:      cal.ObservancePublic,
		StartYear: 2000,
		Month:     time.October,
		Day:       12,
		Observed:  mondayAlt,
		Func:      cal.CalcDayOfMonth,
	}

	// IglesiasEvangelicas represents Reformation Day on 31-Oct. Tuesdays move to
	// the Friday before and Wednesdays to the Friday after (Ley 20.299).
	IglesiasEvangelicas = &cal.Holiday{
		Name:      "Día Nacional de las Iglesias Evangélicas y Protestantes",
		Type:      cal.ObservancePublic,
		StartYear: 2008,
		Month:     time.October,
		Day:       31,
		Observed: []cal.AltDay{
			{Day: time.Tuesday, Offset: -4},
			{Day: time.Wednesday, Offset: 2},
		},
		Func: cal.CalcDayOfMonth,
	}

	// TodosLosSantos represents All Saints' Day on 1-Nov
	TodosLosSantos = aa.AllSaintsDay.Clone(&cal.Holiday{Name: "Día de Todos los Santos", Type: cal.ObservancePublic})

	// InmaculadaConcepcion represents Immaculate Conception on 8-Dec
	InmaculadaConcepcion = aa.ImmaculateConception.Clone(&cal.Holiday{Name: "Inmaculada Concepción", Type: cal.ObservancePublic})

	// Navidad represents Christmas Day on 25-Dec
	Navidad = aa.ChristmasDay.Clone(&cal.Holiday{Name: "Navidad", Type: cal.ObservancePublic})

	// FeriadoBancario represents the bank holiday on 31-Dec. It is not a public
	// holiday, so it is not part of Holidays.
	FeriadoBancario = &cal.Holiday{
		Name:  "Feriado bancario",
		Type:  cal.ObservanceBank,
		Month: time.December,
		Day:   31,
		Func:  cal.CalcDayOfMonth,
	}

	// Holidays provides a list of the standard national holidays
	Holidays = []*cal.Holiday{
		AñoNuevo,
		AñoNuevoAdicional,
		ViernesSanto,
		SabadoSanto,
		Trabajador,
		GloriasNavales,
		CorpusChristi,
		PueblosIndigenas,
		SanPedroYSanPablo,
		VirgenDelCarmen,
		Asunción,
		UnidadNacional,
		FiestasPatriasAdicional,
		FiestasPatrias2004,
		Bicentenario,
		Bicentenario2,
		FiestasPatrias2022,
		IndependenciaNacional,
		GloriasDelEjercito,
		EncuentroDeDosMundos,
		IglesiasEvangelicas,
		TodosLosSantos,
		InmaculadaConcepcion,
		Navidad,
	}
)

// calcWinterSolsticeDate reports the day in June of the winter solstice in
// Chile. The approximation is valid from 2022 to 2099. In 2021 the solstice was
// on 20-Jun at 23:32, but the law set the holiday on 21-Jun.
func calcWinterSolsticeDate(year int) int {
	if year == 2021 {
		return 21
	}
	years := float64(year - 1980)
	return int(math.Floor(21.02 + 0.242194*years - math.Floor(years/4)))
}
