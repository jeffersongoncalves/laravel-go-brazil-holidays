package brazilholidays_test

import (
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	brazilholidays "github.com/jeffersongoncalves/laravel-go-brazil-holidays"
)

func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func TestEaster(t *testing.T) {
	for year, want := range map[int]time.Time{
		2000: date(2000, 4, 23),
		2019: date(2019, 4, 21),
		2024: date(2024, 3, 31),
		2025: date(2025, 4, 20),
		2026: date(2026, 4, 5),
		2038: date(2038, 4, 25),
	} {
		if got := brazilholidays.Easter(year); !got.Equal(want) {
			t.Errorf("Easter(%d) = %s, want %s", year, got.Format(time.DateOnly), want.Format(time.DateOnly))
		}
	}
}

func TestNationalHolidaysOf2026(t *testing.T) {
	want := []string{
		"2026-01-01 Confraternização Universal",
		"2026-04-03 Paixão de Cristo",
		"2026-04-21 Tiradentes",
		"2026-05-01 Dia do Trabalho",
		"2026-09-07 Independência do Brasil",
		"2026-10-12 Nossa Senhora Aparecida",
		"2026-11-02 Finados",
		"2026-11-15 Proclamação da República",
		"2026-11-20 Dia Nacional de Zumbi e da Consciência Negra",
		"2026-12-25 Natal",
	}
	holidays := brazilholidays.New().ForYear(2026)
	if len(holidays) != len(want) {
		t.Fatalf("got %d holidays, want %d", len(holidays), len(want))
	}
	for i, holiday := range holidays {
		if got := holiday.Date.Format(time.DateOnly) + " " + holiday.Name; got != want[i] {
			t.Errorf("holiday %d = %q, want %q", i, got, want[i])
		}
	}
}

func TestConscienciaNegraFrom2024On(t *testing.T) {
	h := brazilholidays.New()
	if h.IsHoliday(date(2023, 11, 20)) || !h.IsHoliday(date(2024, 11, 20)) {
		t.Error("Consciência Negra is a holiday from 2024 on only")
	}
}

func TestOptionalAndExtraHolidays(t *testing.T) {
	holidays := brazilholidays.WithConfig(brazilholidays.Config{
		IncludeOptional: true,
		Extra: []brazilholidays.Extra{
			{Month: time.September, Day: 20, Name: "Revolução Farroupilha"},
			{Month: time.February, Day: 29, Name: "Leap only"},
		},
	}).ForYear(2026)

	names := map[string]string{}
	for _, holiday := range holidays {
		names[holiday.Date.Format(time.DateOnly)] = holiday.Name
	}
	for day, want := range map[string]string{
		"2026-02-16": "Carnaval",
		"2026-02-17": "Carnaval",
		"2026-06-04": "Corpus Christi",
		"2026-09-20": "Revolução Farroupilha",
	} {
		if names[day] != want {
			t.Errorf("%s = %q, want %q", day, names[day], want)
		}
	}
	if len(holidays) != 14 {
		t.Errorf("got %d holidays, want 14 (02-29 skipped on a non-leap year)", len(holidays))
	}
}

func TestBusinessDays(t *testing.T) {
	h := brazilholidays.New()
	if !h.IsBusinessDay(date(2026, 10, 13)) {
		t.Error("Tuesday 2026-10-13 is a business day")
	}
	if h.IsBusinessDay(date(2026, 10, 12)) {
		t.Error("Aparecida is not a business day")
	}
	if h.IsBusinessDay(date(2026, 10, 10)) {
		t.Error("Saturday is not a business day")
	}

	for _, c := range []struct {
		from time.Time
		days int
		want time.Time
	}{
		{date(2026, 10, 9), 1, date(2026, 10, 13)},
		{date(2026, 10, 13), -1, date(2026, 10, 9)},
		{date(2026, 12, 31), 1, date(2027, 1, 4)},
		{date(2026, 10, 9), 0, date(2026, 10, 9)},
	} {
		if got := h.AddBusinessDays(c.from, c.days); !got.Equal(c.want) {
			t.Errorf("AddBusinessDays(%s, %d) = %s, want %s", c.from.Format(time.DateOnly), c.days, got.Format(time.DateOnly), c.want.Format(time.DateOnly))
		}
	}
}

func TestPackageReadsEnvAndCodeConfig(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{brazilholidays.New(func(cfg *brazilholidays.Config) {
			cfg.Extra = append(cfg.Extra, brazilholidays.Extra{Month: time.January, Day: 25, Name: "Aniversário de São Paulo"})
		})},
	}, laraveltest.Env(map[string]string{"BRAZIL_HOLIDAYS_INCLUDE_OPTIONAL": "true"}))

	h := brazilholidays.From(client.Context())
	if !h.IsHoliday(date(2026, 1, 25)) {
		t.Error("extra holiday from code config")
	}
	if !h.IsHoliday(date(2026, 2, 17)) {
		t.Error("optional days from env")
	}
}
