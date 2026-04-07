package task

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type RecurrenceType string

type DayParity string

const (
	RecurrenceNone            RecurrenceType = "none"
	RecurrenceDailyEveryNDays RecurrenceType = "daily_every_n_days"
	RecurrenceMonthlyDays     RecurrenceType = "monthly_days"
	RecurrenceSpecificDates   RecurrenceType = "specific_dates"
	RecurrenceMonthDayParity  RecurrenceType = "month_day_parity"
)

const (
	DayParityEven DayParity = "even"
	DayParityOdd  DayParity = "odd"
)

type Recurrence struct {
	Type       RecurrenceType `json:"type"`
	EveryNDays int            `json:"every_n_days,omitempty"`
	MonthDays  []int          `json:"month_days,omitempty"`
	Dates      []string       `json:"dates,omitempty"`
	DayParity  DayParity      `json:"day_parity,omitempty"`
}

func DefaultRecurrence() Recurrence {
	return Recurrence{Type: RecurrenceNone}
}

func NormalizeRecurrence(input Recurrence) (Recurrence, error) {
	normalized := Recurrence{
		Type:       RecurrenceType(strings.TrimSpace(string(input.Type))),
		EveryNDays: input.EveryNDays,
		MonthDays:  append([]int(nil), input.MonthDays...),
		Dates:      append([]string(nil), input.Dates...),
		DayParity:  DayParity(strings.TrimSpace(string(input.DayParity))),
	}

	if normalized.Type == "" {
		normalized.Type = RecurrenceNone
	}

	switch normalized.Type {
	case RecurrenceNone:
		if normalized.EveryNDays != 0 || len(normalized.MonthDays) > 0 || len(normalized.Dates) > 0 || normalized.DayParity != "" {
			return Recurrence{}, fmt.Errorf("recurrence type %q cannot have additional fields", RecurrenceNone)
		}
		return normalized, nil

	case RecurrenceDailyEveryNDays:
		if normalized.EveryNDays <= 0 {
			return Recurrence{}, fmt.Errorf("every_n_days must be greater than zero")
		}
		if len(normalized.MonthDays) > 0 || len(normalized.Dates) > 0 || normalized.DayParity != "" {
			return Recurrence{}, fmt.Errorf("recurrence type %q has incompatible fields", RecurrenceDailyEveryNDays)
		}
		return normalized, nil

	case RecurrenceMonthlyDays:
		if normalized.EveryNDays != 0 || len(normalized.Dates) > 0 || normalized.DayParity != "" {
			return Recurrence{}, fmt.Errorf("recurrence type %q has incompatible fields", RecurrenceMonthlyDays)
		}
		if len(normalized.MonthDays) == 0 {
			return Recurrence{}, fmt.Errorf("month_days must not be empty")
		}

		normalized.MonthDays = uniqueInts(normalized.MonthDays)
		for _, day := range normalized.MonthDays {
			if day < 1 || day > 30 {
				return Recurrence{}, fmt.Errorf("month day %d is out of allowed range [1..30]", day)
			}
		}

		return normalized, nil

	case RecurrenceSpecificDates:
		if normalized.EveryNDays != 0 || len(normalized.MonthDays) > 0 || normalized.DayParity != "" {
			return Recurrence{}, fmt.Errorf("recurrence type %q has incompatible fields", RecurrenceSpecificDates)
		}
		if len(normalized.Dates) == 0 {
			return Recurrence{}, fmt.Errorf("dates must not be empty")
		}

		seen := make(map[string]struct{}, len(normalized.Dates))
		cleanDates := make([]string, 0, len(normalized.Dates))
		for _, rawDate := range normalized.Dates {
			parsedDate, err := parseDateOnly(rawDate)
			if err != nil {
				return Recurrence{}, err
			}

			formatted := parsedDate.Format(time.DateOnly)
			if _, ok := seen[formatted]; ok {
				continue
			}

			seen[formatted] = struct{}{}
			cleanDates = append(cleanDates, formatted)
		}
		sort.Strings(cleanDates)
		normalized.Dates = cleanDates

		return normalized, nil

	case RecurrenceMonthDayParity:
		if normalized.EveryNDays != 0 || len(normalized.MonthDays) > 0 || len(normalized.Dates) > 0 {
			return Recurrence{}, fmt.Errorf("recurrence type %q has incompatible fields", RecurrenceMonthDayParity)
		}
		if normalized.DayParity != DayParityEven && normalized.DayParity != DayParityOdd {
			return Recurrence{}, fmt.Errorf("day_parity must be one of: %q, %q", DayParityEven, DayParityOdd)
		}
		return normalized, nil

	default:
		return Recurrence{}, fmt.Errorf("unknown recurrence type: %q", normalized.Type)
	}
}

func (r Recurrence) MatchesDate(date time.Time, anchor time.Time) bool {
	normalized, err := NormalizeRecurrence(r)
	if err != nil {
		return false
	}

	targetDate := toUTCDate(date)
	startDate := toUTCDate(anchor)
	if targetDate.Before(startDate) {
		return false
	}

	switch normalized.Type {
	case RecurrenceNone:
		return true
	case RecurrenceDailyEveryNDays:
		daysDiff := int(targetDate.Sub(startDate).Hours() / 24)
		return daysDiff%normalized.EveryNDays == 0
	case RecurrenceMonthlyDays:
		day := targetDate.Day()
		for _, monthDay := range normalized.MonthDays {
			if day == monthDay {
				return true
			}
		}
		return false
	case RecurrenceSpecificDates:
		dateKey := targetDate.Format(time.DateOnly)
		idx := sort.SearchStrings(normalized.Dates, dateKey)
		return idx < len(normalized.Dates) && normalized.Dates[idx] == dateKey
	case RecurrenceMonthDayParity:
		day := targetDate.Day()
		if normalized.DayParity == DayParityEven {
			return day%2 == 0
		}
		return day%2 != 0
	default:
		return false
	}
}

func uniqueInts(values []int) []int {
	seen := make(map[int]struct{}, len(values))
	result := make([]int, 0, len(values))

	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}

		seen[value] = struct{}{}
		result = append(result, value)
	}

	sort.Ints(result)

	return result
}

func parseDateOnly(rawDate string) (time.Time, error) {
	date := strings.TrimSpace(rawDate)
	if date == "" {
		return time.Time{}, fmt.Errorf("date must not be empty")
	}

	parsedDate, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q, expected YYYY-MM-DD", rawDate)
	}

	return parsedDate, nil
}

func toUTCDate(value time.Time) time.Time {
	year, month, day := value.UTC().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
