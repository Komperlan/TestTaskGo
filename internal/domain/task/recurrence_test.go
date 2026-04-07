package task

import (
	"testing"
	"time"
)

func TestNormalizeRecurrence(t *testing.T) {
	tests := []struct {
		name    string
		input   Recurrence
		want    Recurrence
		wantErr bool
	}{
		{
			name:  "empty becomes none",
			input: Recurrence{},
			want:  Recurrence{Type: RecurrenceNone},
		},
		{
			name: "daily recurrence",
			input: Recurrence{
				Type:       RecurrenceDailyEveryNDays,
				EveryNDays: 2,
			},
			want: Recurrence{
				Type:       RecurrenceDailyEveryNDays,
				EveryNDays: 2,
			},
		},
		{
			name: "monthly days deduplicated and sorted",
			input: Recurrence{
				Type:      RecurrenceMonthlyDays,
				MonthDays: []int{15, 1, 15, 30},
			},
			want: Recurrence{
				Type:      RecurrenceMonthlyDays,
				MonthDays: []int{1, 15, 30},
			},
		},
		{
			name: "specific dates deduplicated and sorted",
			input: Recurrence{
				Type:  RecurrenceSpecificDates,
				Dates: []string{"2026-04-21", "2026-04-07", "2026-04-21"},
			},
			want: Recurrence{
				Type:  RecurrenceSpecificDates,
				Dates: []string{"2026-04-07", "2026-04-21"},
			},
		},
		{
			name: "parity recurrence",
			input: Recurrence{
				Type:      RecurrenceMonthDayParity,
				DayParity: DayParityEven,
			},
			want: Recurrence{
				Type:      RecurrenceMonthDayParity,
				DayParity: DayParityEven,
			},
		},
		{
			name: "monthly day out of range",
			input: Recurrence{
				Type:      RecurrenceMonthlyDays,
				MonthDays: []int{31},
			},
			wantErr: true,
		},
		{
			name: "invalid specific date",
			input: Recurrence{
				Type:  RecurrenceSpecificDates,
				Dates: []string{"2026-13-01"},
			},
			wantErr: true,
		},
		{
			name: "incompatible fields",
			input: Recurrence{
				Type:       RecurrenceDailyEveryNDays,
				EveryNDays: 1,
				MonthDays:  []int{1},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeRecurrence(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got.Type != tt.want.Type {
				t.Fatalf("type mismatch: got %q want %q", got.Type, tt.want.Type)
			}
			if got.EveryNDays != tt.want.EveryNDays {
				t.Fatalf("every_n_days mismatch: got %d want %d", got.EveryNDays, tt.want.EveryNDays)
			}
			if got.DayParity != tt.want.DayParity {
				t.Fatalf("day_parity mismatch: got %q want %q", got.DayParity, tt.want.DayParity)
			}
			if !equalIntSlices(got.MonthDays, tt.want.MonthDays) {
				t.Fatalf("month_days mismatch: got %v want %v", got.MonthDays, tt.want.MonthDays)
			}
			if !equalStringSlices(got.Dates, tt.want.Dates) {
				t.Fatalf("dates mismatch: got %v want %v", got.Dates, tt.want.Dates)
			}
		})
	}
}

func TestRecurrenceMatchesDate(t *testing.T) {
	anchor := mustDate(t, "2026-04-01")

	tests := []struct {
		name       string
		recurrence Recurrence
		date       string
		want       bool
	}{
		{
			name:       "none matches after creation date",
			recurrence: Recurrence{Type: RecurrenceNone},
			date:       "2026-04-10",
			want:       true,
		},
		{
			name:       "none does not match before creation date",
			recurrence: Recurrence{Type: RecurrenceNone},
			date:       "2026-03-31",
			want:       false,
		},
		{
			name: "daily every 2 days matches",
			recurrence: Recurrence{
				Type:       RecurrenceDailyEveryNDays,
				EveryNDays: 2,
			},
			date: "2026-04-05",
			want: true,
		},
		{
			name: "daily every 2 days does not match",
			recurrence: Recurrence{
				Type:       RecurrenceDailyEveryNDays,
				EveryNDays: 2,
			},
			date: "2026-04-06",
			want: false,
		},
		{
			name: "monthly matches configured day",
			recurrence: Recurrence{
				Type:      RecurrenceMonthlyDays,
				MonthDays: []int{5, 20},
			},
			date: "2026-04-20",
			want: true,
		},
		{
			name: "specific dates matches",
			recurrence: Recurrence{
				Type:  RecurrenceSpecificDates,
				Dates: []string{"2026-03-30", "2026-04-21"},
			},
			date: "2026-04-21",
			want: true,
		},
		{
			name: "specific dates before creation date does not match",
			recurrence: Recurrence{
				Type:  RecurrenceSpecificDates,
				Dates: []string{"2026-03-30"},
			},
			date: "2026-03-30",
			want: false,
		},
		{
			name: "specific dates does not match",
			recurrence: Recurrence{
				Type:  RecurrenceSpecificDates,
				Dates: []string{"2026-04-07", "2026-04-21"},
			},
			date: "2026-04-22",
			want: false,
		},
		{
			name: "parity even matches",
			recurrence: Recurrence{
				Type:      RecurrenceMonthDayParity,
				DayParity: DayParityEven,
			},
			date: "2026-04-08",
			want: true,
		},
		{
			name: "parity odd does not match even day",
			recurrence: Recurrence{
				Type:      RecurrenceMonthDayParity,
				DayParity: DayParityOdd,
			},
			date: "2026-04-08",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date := mustDate(t, tt.date)
			if got := tt.recurrence.MatchesDate(date, anchor); got != tt.want {
				t.Fatalf("matches mismatch: got %v want %v", got, tt.want)
			}
		})
	}
}

func mustDate(t *testing.T, value string) time.Time {
	t.Helper()

	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		t.Fatalf("parse date %q: %v", value, err)
	}

	return date
}

func equalIntSlices(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
