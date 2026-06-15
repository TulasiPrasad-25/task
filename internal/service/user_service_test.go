package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name string
		dob  string
		now  string
		want int
	}{
		{name: "birthday already passed", dob: "1990-05-10", now: "2026-06-15", want: 36},
		{name: "birthday today", dob: "1990-06-15", now: "2026-06-15", want: 36},
		{name: "birthday upcoming", dob: "1990-12-01", now: "2026-06-15", want: 35},
		{name: "leap day before normalized birthday", dob: "2000-02-29", now: "2026-02-28", want: 25},
		{name: "leap day after normalized birthday", dob: "2000-02-29", now: "2026-03-01", want: 26},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dob := mustDate(t, tt.dob)
			now := mustDate(t, tt.now)
			if got := CalculateAge(dob, now); got != tt.want {
				t.Fatalf("CalculateAge() = %d, want %d", got, tt.want)
			}
		})
	}
}

func mustDate(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}
