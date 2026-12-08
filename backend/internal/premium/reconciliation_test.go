package premium

import (
	"testing"
	"time"
)

func TestApplicablePeriodPreservesCoverageBoundaries(t *testing.T) {
	day := func(day int) time.Time { return time.Date(2030, 5, day, 0, 0, 0, 0, time.UTC) }
	periods := []paidPeriod{
		{CheckoutID: "previous", Start: day(1), End: day(6)},
		{CheckoutID: "next", Start: day(13), End: day(20)},
		{CheckoutID: "next", Start: day(20), End: day(26)},
	}
	for _, tc := range []struct {
		now, start, end int
	}{{4, 1, 6}, {9, 13, 26}, {16, 13, 26}, {25, 13, 26}} {
		period := applicablePeriod(periods, day(tc.now))
		if period == nil || !period.Start.Equal(day(tc.start)) || !period.End.Equal(day(tc.end)) {
			t.Fatalf("unexpected period on day %d: %+v", tc.now, period)
		}
	}
}

func TestBillingMonthClampsTheEndOfTheCalendarMonth(t *testing.T) {
	zone := time.FixedZone("billing", -3*3600)
	start := time.Date(2032, 1, 31, 18, 30, 0, 0, zone)
	want := time.Date(2032, 2, 29, 18, 30, 0, 0, zone)
	if got := addBillingMonths(start, 1); !got.Equal(want) || got.Location() != zone {
		t.Fatalf("got %s, want %s", got, want)
	}
}
