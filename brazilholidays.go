// Package brazilholidays computes Brazilian national holidays and business days
// for Laravel for Go.
//
// Install it in bootstrap/app.go and read it from any handler:
//
//	Packages: []laravel.Package{brazilholidays.New()},
//
//	brazilholidays.From(r).IsBusinessDay(time.Now())
package brazilholidays

import (
	"context"
	"slices"
	"time"

	laravel "go.laravel.com"
)

// Config holds the package settings.
type Config struct {
	// IncludeOptional treats the federal "pontos facultativos" (Carnival Monday
	// and Tuesday, Corpus Christi) as holidays. Env: BRAZIL_HOLIDAYS_INCLUDE_OPTIONAL.
	IncludeOptional bool
	// Extra lists yearly state or municipal holidays.
	Extra []Extra
}

// Extra is a holiday on the same day every year.
type Extra struct {
	Month time.Month
	Day   int
	Name  string
}

// Holiday is one holiday of a year.
type Holiday struct {
	Date time.Time
	Name string
}

// Holidays computes holidays and business days. The zero value only knows the
// national holidays.
type Holidays struct {
	config    Config
	configure []func(cfg *Config)
}

// New returns the package. Each configure function runs after the env is read,
// so code can add extra holidays:
//
//	brazilholidays.New(func(cfg *brazilholidays.Config) {
//		cfg.Extra = append(cfg.Extra, brazilholidays.Extra{Month: time.September, Day: 20, Name: "Revolução Farroupilha"})
//	})
func New(configure ...func(cfg *Config)) *Holidays {
	h := &Holidays{configure: configure}
	h.apply(Config{})
	return h
}

// WithConfig returns a Holidays for cfg, for use without the framework.
func WithConfig(cfg Config) *Holidays {
	return &Holidays{config: cfg}
}

func (h *Holidays) apply(cfg Config) {
	for _, configure := range h.configure {
		configure(&cfg)
	}
	h.config = cfg
}

// Register reads the env and installs the package's services.
func (h *Holidays) Register(app *laravel.Registrar) error {
	h.apply(Config{IncludeOptional: app.Env().Bool("BRAZIL_HOLIDAYS_INCLUDE_OPTIONAL", false)})
	app.Services(h)
	return nil
}

// From returns the Holidays installed on ctx's application.
func From(ctx context.Context) *Holidays {
	return laravel.ServicesOf[*Holidays](ctx)
}

func day(year int, month time.Month, d int) time.Time {
	return time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
}

// ForYear lists the holidays of year, sorted by date.
func (h *Holidays) ForYear(year int) []Holiday {
	easter := Easter(year)
	shift := func(days int) time.Time { return easter.AddDate(0, 0, days) }

	byDate := map[time.Time]string{
		day(year, time.January, 1):   "Confraternização Universal",
		shift(-2):                    "Paixão de Cristo",
		day(year, time.April, 21):    "Tiradentes",
		day(year, time.May, 1):       "Dia do Trabalho",
		day(year, time.September, 7): "Independência do Brasil",
		day(year, time.October, 12):  "Nossa Senhora Aparecida",
		day(year, time.November, 2):  "Finados",
		day(year, time.November, 15): "Proclamação da República",
		day(year, time.December, 25): "Natal",
	}

	// Lei 14.759/2023
	if year >= 2024 {
		byDate[day(year, time.November, 20)] = "Dia Nacional de Zumbi e da Consciência Negra"
	}

	if h.config.IncludeOptional {
		byDate[shift(-48)] = "Carnaval"
		byDate[shift(-47)] = "Carnaval"
		byDate[shift(60)] = "Corpus Christi"
	}

	for _, extra := range h.config.Extra {
		date := day(year, extra.Month, extra.Day)
		// ponytail: invalid dates (e.g. 02-29 off leap years) normalize into the next month, so skip them.
		if date.Month() == extra.Month && date.Day() == extra.Day {
			byDate[date] = extra.Name
		}
	}

	holidays := make([]Holiday, 0, len(byDate))
	for date, name := range byDate {
		holidays = append(holidays, Holiday{Date: date, Name: name})
	}
	slices.SortFunc(holidays, func(a, b Holiday) int { return a.Date.Compare(b.Date) })
	return holidays
}

func dateOf(t time.Time) time.Time {
	return day(t.Year(), t.Month(), t.Day())
}

// IsHoliday reports whether t's calendar date is a holiday.
func (h *Holidays) IsHoliday(t time.Time) bool {
	date := dateOf(t)
	return slices.ContainsFunc(h.ForYear(date.Year()), func(holiday Holiday) bool {
		return holiday.Date.Equal(date)
	})
}

// IsBusinessDay reports whether t's calendar date is neither a weekend day nor a holiday.
func (h *Holidays) IsBusinessDay(t time.Time) bool {
	weekday := t.Weekday()
	return weekday != time.Saturday && weekday != time.Sunday && !h.IsHoliday(t)
}

// AddBusinessDays moves forward (or backward, when days is negative) the given
// number of business days. The result is t's calendar date at midnight UTC.
func (h *Holidays) AddBusinessDays(t time.Time, days int) time.Time {
	date := dateOf(t)
	step := 1
	if days < 0 {
		step, days = -1, -days
	}
	for days > 0 {
		date = date.AddDate(0, 0, step)
		if h.IsBusinessDay(date) {
			days--
		}
	}
	return date
}

// Easter returns Easter Sunday of year (Anonymous Gregorian algorithm).
func Easter(year int) time.Time {
	a, b, c := year%19, year/100, year%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	d2 := (h+l-7*m+114)%31 + 1
	return day(year, time.Month(month), d2)
}
