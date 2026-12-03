![Laravel Go Brazil Holidays](banners/laravel-go-brazil-holidays.png)

# Laravel Go Brazil Holidays

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-brazil-holidays?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-brazil-holidays/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-brazil-holidays/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-brazil-holidays/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-brazil-holidays?style=flat-square)](LICENSE.md)

Brazilian national holidays and business-day math for [Laravel for Go](https://laravel.com/go).
Go port of [jeffersongoncalves/laravel-brazil-holidays](https://github.com/jeffersongoncalves/laravel-brazil-holidays).

> Laravel for Go is in beta (0.x). This package follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-brazil-holidays
```

Install the package in `bootstrap/app.go`:

```go
import brazilholidays "github.com/jeffersongoncalves/laravel-go-brazil-holidays"

laravel.Options{
	Packages: []laravel.Package{brazilholidays.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `BRAZIL_HOLIDAYS_INCLUDE_OPTIONAL` | `false` | Treat federal "pontos facultativos" (Carnival Monday/Tuesday, Corpus Christi) as holidays |

Extra state or municipal holidays go in code:

```go
brazilholidays.New(func(cfg *brazilholidays.Config) {
	cfg.Extra = append(cfg.Extra, brazilholidays.Extra{Month: time.September, Day: 20, Name: "Revolução Farroupilha"})
})
```

## Usage

```go
func deadline(r *web.Request) *web.Response {
	holidays := brazilholidays.From(r)

	holidays.IsHoliday(time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC))   // true (Consciência Negra, from 2024 on)
	holidays.IsBusinessDay(time.Date(2026, 10, 12, 0, 0, 0, 0, time.UTC)) // false (Nossa Senhora Aparecida)
	holidays.ForYear(2026)                                                // []Holiday, sorted by date
	next := holidays.AddBusinessDays(time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC), 1)

	return web.Text(next.Format(time.DateOnly)) // "2026-10-13"
}
```

`AddBusinessDays` accepts negative values to go backwards and returns the calendar date at midnight UTC. `brazilholidays.Easter(year)` returns Easter Sunday.

The package also works without the framework: `brazilholidays.New()` or `brazilholidays.WithConfig(brazilholidays.Config{...})`.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
