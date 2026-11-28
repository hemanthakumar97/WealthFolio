package services

import (
	"testing"
	"time"
)

func TestMarketOpen(t *testing.T) {
	cases := []struct {
		name string
		at   time.Time
		want bool
	}{
		{"Indian market", time.Date(2026, 6, 1, 10, 0, 0, 0, time.FixedZone("IST", 5*3600+30*60)), true},
		{"Indian close", time.Date(2026, 6, 1, 15, 30, 0, 0, time.FixedZone("IST", 5*3600+30*60)), false},
		{"US market", time.Date(2026, 6, 1, 10, 0, 0, 0, mustLocation(t, "America/New_York")), true},
		{"US weekend", time.Date(2026, 6, 6, 10, 0, 0, 0, mustLocation(t, "America/New_York")), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := marketOpen(tc.at); got != tc.want {
				t.Fatalf("marketOpen(%s) = %v, want %v", tc.at, got, tc.want)
			}
		})
	}
}

func TestATHMinimumIncrease(t *testing.T) {
	if meaningfulATHProfit(10010, 10000, 5) {
		t.Fatal("₹10,010 must not pass the 5% ATH threshold above ₹10,000")
	}
	if meaningfulATHProfit(10010, 10000, 1) {
		t.Fatal("a configured threshold below 5% must still use the 5% minimum")
	}
	if !meaningfulATHProfit(10500, 10000, 5) {
		t.Fatal("₹10,500 must pass the 5% ATH threshold above ₹10,000")
	}
}

func mustLocation(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}
