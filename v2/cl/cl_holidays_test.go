// (c) Rick Arnold. Licensed under the BSD license (see LICENSE).

package cl

import (
	"reflect"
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
		{AñoNuevo, 2000, d(2000, 1, 1), d(2000, 1, 1)},
		{AñoNuevo, 2017, d(2017, 1, 1), d(2017, 1, 1)},
		{AñoNuevo, 2022, d(2022, 1, 1), d(2022, 1, 1)},
		{AñoNuevo, 2026, d(2026, 1, 1), d(2026, 1, 1)},

		{AñoNuevoAdicional, 2006, time.Time{}, time.Time{}}, // before Ley 20.983
		{AñoNuevoAdicional, 2017, d(2017, 1, 2), d(2017, 1, 2)},
		{AñoNuevoAdicional, 2018, time.Time{}, time.Time{}},
		{AñoNuevoAdicional, 2022, time.Time{}, time.Time{}},
		{AñoNuevoAdicional, 2023, d(2023, 1, 2), d(2023, 1, 2)},
		{AñoNuevoAdicional, 2024, time.Time{}, time.Time{}},
		{AñoNuevoAdicional, 2034, d(2034, 1, 2), d(2034, 1, 2)},

		{ViernesSanto, 2000, d(2000, 4, 21), d(2000, 4, 21)},
		{ViernesSanto, 2008, d(2008, 3, 21), d(2008, 3, 21)},
		{ViernesSanto, 2019, d(2019, 4, 19), d(2019, 4, 19)},
		{ViernesSanto, 2024, d(2024, 3, 29), d(2024, 3, 29)},
		{ViernesSanto, 2026, d(2026, 4, 3), d(2026, 4, 3)},

		{SabadoSanto, 2000, d(2000, 4, 22), d(2000, 4, 22)},
		{SabadoSanto, 2008, d(2008, 3, 22), d(2008, 3, 22)},
		{SabadoSanto, 2019, d(2019, 4, 20), d(2019, 4, 20)},
		{SabadoSanto, 2024, d(2024, 3, 30), d(2024, 3, 30)},
		{SabadoSanto, 2026, d(2026, 4, 4), d(2026, 4, 4)},

		{Trabajador, 2000, d(2000, 5, 1), d(2000, 5, 1)},
		{Trabajador, 2017, d(2017, 5, 1), d(2017, 5, 1)},
		{Trabajador, 2022, d(2022, 5, 1), d(2022, 5, 1)},
		{Trabajador, 2026, d(2026, 5, 1), d(2026, 5, 1)},

		{GloriasNavales, 2000, d(2000, 5, 21), d(2000, 5, 21)},
		{GloriasNavales, 2017, d(2017, 5, 21), d(2017, 5, 21)},
		{GloriasNavales, 2022, d(2022, 5, 21), d(2022, 5, 21)},
		{GloriasNavales, 2026, d(2026, 5, 21), d(2026, 5, 21)},

		{CorpusChristi, 1999, time.Time{}, time.Time{}},
		{CorpusChristi, 2000, d(2000, 6, 22), d(2000, 6, 19)},
		{CorpusChristi, 2001, d(2001, 6, 14), d(2001, 6, 11)},
		{CorpusChristi, 2005, d(2005, 5, 26), d(2005, 5, 23)},
		{CorpusChristi, 2006, d(2006, 6, 15), d(2006, 6, 12)},
		{CorpusChristi, 2007, time.Time{}, time.Time{}},

		{PueblosIndigenas, 2020, time.Time{}, time.Time{}},
		{PueblosIndigenas, 2021, d(2021, 6, 21), d(2021, 6, 21)}, // set by the law
		{PueblosIndigenas, 2022, d(2022, 6, 21), d(2022, 6, 21)},
		{PueblosIndigenas, 2023, d(2023, 6, 21), d(2023, 6, 21)},
		{PueblosIndigenas, 2024, d(2024, 6, 20), d(2024, 6, 20)},
		{PueblosIndigenas, 2025, d(2025, 6, 20), d(2025, 6, 20)},
		{PueblosIndigenas, 2026, d(2026, 6, 21), d(2026, 6, 21)},
		{PueblosIndigenas, 2027, d(2027, 6, 21), d(2027, 6, 21)},
		{PueblosIndigenas, 2028, d(2028, 6, 20), d(2028, 6, 20)},
		{PueblosIndigenas, 2046, d(2046, 6, 21), d(2046, 6, 21)},
		{PueblosIndigenas, 2050, d(2050, 6, 20), d(2050, 6, 20)},
		{PueblosIndigenas, 2075, d(2075, 6, 21), d(2075, 6, 21)},
		{PueblosIndigenas, 2079, d(2079, 6, 20), d(2079, 6, 20)},
		{PueblosIndigenas, 2099, d(2099, 6, 20), d(2099, 6, 20)},
		{PueblosIndigenas, 2100, time.Time{}, time.Time{}},

		{SanPedroYSanPablo, 1999, time.Time{}, time.Time{}},
		{SanPedroYSanPablo, 2020, d(2020, 6, 29), d(2020, 6, 29)}, // Monday
		{SanPedroYSanPablo, 2021, d(2021, 6, 29), d(2021, 6, 28)}, // Tuesday
		{SanPedroYSanPablo, 2022, d(2022, 6, 29), d(2022, 6, 27)}, // Wednesday
		{SanPedroYSanPablo, 2023, d(2023, 6, 29), d(2023, 6, 26)}, // Thursday
		{SanPedroYSanPablo, 2018, d(2018, 6, 29), d(2018, 7, 2)},  // Friday
		{SanPedroYSanPablo, 2024, d(2024, 6, 29), d(2024, 6, 29)}, // Saturday
		{SanPedroYSanPablo, 2025, d(2025, 6, 29), d(2025, 6, 29)}, // Sunday

		{VirgenDelCarmen, 2006, time.Time{}, time.Time{}},
		{VirgenDelCarmen, 2007, d(2007, 7, 16), d(2007, 7, 16)},
		{VirgenDelCarmen, 2026, d(2026, 7, 16), d(2026, 7, 16)},

		{Asunción, 2000, d(2000, 8, 15), d(2000, 8, 15)},
		{Asunción, 2017, d(2017, 8, 15), d(2017, 8, 15)},
		{Asunción, 2022, d(2022, 8, 15), d(2022, 8, 15)},
		{Asunción, 2026, d(2026, 8, 15), d(2026, 8, 15)},

		{UnidadNacional, 1999, time.Time{}, time.Time{}},
		{UnidadNacional, 2000, d(2000, 9, 4), d(2000, 9, 4)},
		{UnidadNacional, 2001, d(2001, 9, 3), d(2001, 9, 3)},
		{UnidadNacional, 2002, time.Time{}, time.Time{}},

		{FiestasPatriasAdicional, 2001, time.Time{}, time.Time{}},
		{FiestasPatriasAdicional, 2002, time.Time{}, time.Time{}},
		{FiestasPatriasAdicional, 2007, d(2007, 9, 17), d(2007, 9, 17)},
		{FiestasPatriasAdicional, 2010, time.Time{}, time.Time{}},
		{FiestasPatriasAdicional, 2012, d(2012, 9, 17), d(2012, 9, 17)},
		{FiestasPatriasAdicional, 2013, d(2013, 9, 20), d(2013, 9, 20)},
		{FiestasPatriasAdicional, 2016, time.Time{}, time.Time{}},
		{FiestasPatriasAdicional, 2018, d(2018, 9, 17), d(2018, 9, 17)},
		{FiestasPatriasAdicional, 2019, d(2019, 9, 20), d(2019, 9, 20)},
		{FiestasPatriasAdicional, 2020, time.Time{}, time.Time{}},
		{FiestasPatriasAdicional, 2021, d(2021, 9, 17), d(2021, 9, 17)},
		{FiestasPatriasAdicional, 2022, time.Time{}, time.Time{}},
		{FiestasPatriasAdicional, 2023, time.Time{}, time.Time{}},
		{FiestasPatriasAdicional, 2024, d(2024, 9, 20), d(2024, 9, 20)},
		{FiestasPatriasAdicional, 2025, time.Time{}, time.Time{}},
		{FiestasPatriasAdicional, 2027, d(2027, 9, 17), d(2027, 9, 17)},

		{FiestasPatrias2004, 2003, time.Time{}, time.Time{}},
		{FiestasPatrias2004, 2004, d(2004, 9, 17), d(2004, 9, 17)},
		{FiestasPatrias2004, 2005, time.Time{}, time.Time{}},

		{Bicentenario, 2009, time.Time{}, time.Time{}},
		{Bicentenario, 2010, d(2010, 9, 17), d(2010, 9, 17)},
		{Bicentenario, 2011, time.Time{}, time.Time{}},

		{Bicentenario2, 2009, time.Time{}, time.Time{}},
		{Bicentenario2, 2010, d(2010, 9, 20), d(2010, 9, 20)},
		{Bicentenario2, 2011, time.Time{}, time.Time{}},

		{FiestasPatrias2022, 2021, time.Time{}, time.Time{}},
		{FiestasPatrias2022, 2022, d(2022, 9, 16), d(2022, 9, 16)},
		{FiestasPatrias2022, 2023, time.Time{}, time.Time{}},

		{IndependenciaNacional, 2000, d(2000, 9, 18), d(2000, 9, 18)},
		{IndependenciaNacional, 2017, d(2017, 9, 18), d(2017, 9, 18)},
		{IndependenciaNacional, 2022, d(2022, 9, 18), d(2022, 9, 18)},
		{IndependenciaNacional, 2026, d(2026, 9, 18), d(2026, 9, 18)},

		{GloriasDelEjercito, 2000, d(2000, 9, 19), d(2000, 9, 19)},
		{GloriasDelEjercito, 2017, d(2017, 9, 19), d(2017, 9, 19)},
		{GloriasDelEjercito, 2022, d(2022, 9, 19), d(2022, 9, 19)},
		{GloriasDelEjercito, 2026, d(2026, 9, 19), d(2026, 9, 19)},

		{EncuentroDeDosMundos, 1999, time.Time{}, time.Time{}},
		{EncuentroDeDosMundos, 2020, d(2020, 10, 12), d(2020, 10, 12)}, // Monday
		{EncuentroDeDosMundos, 2021, d(2021, 10, 12), d(2021, 10, 11)}, // Tuesday
		{EncuentroDeDosMundos, 2022, d(2022, 10, 12), d(2022, 10, 10)}, // Wednesday
		{EncuentroDeDosMundos, 2023, d(2023, 10, 12), d(2023, 10, 9)},  // Thursday
		{EncuentroDeDosMundos, 2018, d(2018, 10, 12), d(2018, 10, 15)}, // Friday
		{EncuentroDeDosMundos, 2024, d(2024, 10, 12), d(2024, 10, 12)}, // Saturday
		{EncuentroDeDosMundos, 2025, d(2025, 10, 12), d(2025, 10, 12)}, // Sunday

		{IglesiasEvangelicas, 2007, time.Time{}, time.Time{}},
		{IglesiasEvangelicas, 2008, d(2008, 10, 31), d(2008, 10, 31)}, // Friday
		{IglesiasEvangelicas, 2017, d(2017, 10, 31), d(2017, 10, 27)}, // Tuesday
		{IglesiasEvangelicas, 2018, d(2018, 10, 31), d(2018, 11, 2)},  // Wednesday
		{IglesiasEvangelicas, 2019, d(2019, 10, 31), d(2019, 10, 31)}, // Thursday
		{IglesiasEvangelicas, 2020, d(2020, 10, 31), d(2020, 10, 31)}, // Saturday
		{IglesiasEvangelicas, 2021, d(2021, 10, 31), d(2021, 10, 31)}, // Sunday
		{IglesiasEvangelicas, 2022, d(2022, 10, 31), d(2022, 10, 31)}, // Monday
		{IglesiasEvangelicas, 2023, d(2023, 10, 31), d(2023, 10, 27)}, // Tuesday

		{TodosLosSantos, 2000, d(2000, 11, 1), d(2000, 11, 1)},
		{TodosLosSantos, 2017, d(2017, 11, 1), d(2017, 11, 1)},
		{TodosLosSantos, 2022, d(2022, 11, 1), d(2022, 11, 1)},
		{TodosLosSantos, 2026, d(2026, 11, 1), d(2026, 11, 1)},

		{InmaculadaConcepcion, 2000, d(2000, 12, 8), d(2000, 12, 8)},
		{InmaculadaConcepcion, 2017, d(2017, 12, 8), d(2017, 12, 8)},
		{InmaculadaConcepcion, 2022, d(2022, 12, 8), d(2022, 12, 8)},
		{InmaculadaConcepcion, 2026, d(2026, 12, 8), d(2026, 12, 8)},

		{Navidad, 2000, d(2000, 12, 25), d(2000, 12, 25)},
		{Navidad, 2017, d(2017, 12, 25), d(2017, 12, 25)},
		{Navidad, 2022, d(2022, 12, 25), d(2022, 12, 25)},
		{Navidad, 2026, d(2026, 12, 25), d(2026, 12, 25)},

		{FeriadoBancario, 2000, d(2000, 12, 31), d(2000, 12, 31)},
		{FeriadoBancario, 2017, d(2017, 12, 31), d(2017, 12, 31)},
		{FeriadoBancario, 2022, d(2022, 12, 31), d(2022, 12, 31)},
		{FeriadoBancario, 2026, d(2026, 12, 31), d(2026, 12, 31)},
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

// TestCalendar checks the complete list of observed holidays of some years.
func TestCalendar(t *testing.T) {
	c := cal.NewBusinessCalendar()
	c.AddHoliday(Holidays...)

	tests := map[int][]string{
		2000: {
			"01-01", "04-21", "04-22", "05-01", "05-21", "06-19", "06-26", "08-15",
			"09-04", "09-18", "09-19", "10-09", "11-01", "12-08", "12-25",
		},
		2004: {
			"01-01", "04-09", "04-10", "05-01", "05-21", "06-07", "06-28", "08-15",
			"09-17", "09-18", "09-19", "10-11", "11-01", "12-08", "12-25",
		},
		2010: {
			"01-01", "04-02", "04-03", "05-01", "05-21", "06-28", "07-16", "08-15",
			"09-17", "09-18", "09-19", "09-20", "10-11", "10-31", "11-01", "12-08", "12-25",
		},
		2022: {
			"01-01", "04-15", "04-16", "05-01", "05-21", "06-21", "06-27", "07-16",
			"08-15", "09-16", "09-18", "09-19", "10-10", "10-31", "11-01", "12-08", "12-25",
		},
		2023: {
			"01-01", "01-02", "04-07", "04-08", "05-01", "05-21", "06-21", "06-26",
			"07-16", "08-15", "09-18", "09-19", "10-09", "10-27", "11-01", "12-08", "12-25",
		},
		2024: {
			"01-01", "03-29", "03-30", "05-01", "05-21", "06-20", "06-29", "07-16",
			"08-15", "09-18", "09-19", "09-20", "10-12", "10-31", "11-01", "12-08", "12-25",
		},
		2026: {
			"01-01", "04-03", "04-04", "05-01", "05-21", "06-21", "06-29", "07-16",
			"08-15", "09-18", "09-19", "10-12", "10-31", "11-01", "12-08", "12-25",
		},
	}

	for year, want := range tests {
		var got []string
		for n := 1; n <= 366; n++ {
			day := time.Date(year, time.January, n, 12, 0, 0, 0, cal.DefaultLoc)
			if _, obs, _ := c.IsHoliday(day); obs && day.Year() == year {
				got = append(got, day.Format("01-02"))
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%d: got %v, want %v", year, got, want)
		}
	}

	for _, h := range Holidays {
		if h.Type != cal.ObservancePublic {
			t.Errorf("%s: got type %d, want %d", h.Name, h.Type, cal.ObservancePublic)
		}
	}
	if FeriadoBancario.Type != cal.ObservanceBank {
		t.Errorf("%s: got type %d, want %d", FeriadoBancario.Name, FeriadoBancario.Type, cal.ObservanceBank)
	}
}
