package time_utils

import (
	"testing"
	"time"
)

func TestAZeroTimeInAnyLocationIsZeroAndOpen(t *testing.T) {
	located := time.Time{}.In(time.FixedZone("LMT", -17762))
	if !IsZero(&located) {
		t.Fatal("IsZero must ignore the location")
	}
	if PtrTo(located) != nil {
		t.Fatal("PtrTo must drop a located zero")
	}
	now := time.Now()
	open := TimeSegment{Start: now.Add(-time.Hour), End: located}
	if !open.Contains(now.AddDate(100, 0, 0), true) {
		t.Fatal("a located zero end must be open")
	}
	if !lessThanEnd(now, located) || greaterThanEnd(now, located) {
		t.Fatal("a located zero end must be +inf")
	}
}

func TestContainsIsExactToTheNanosecond(t *testing.T) {
	boundary := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	before := boundary.Add(-time.Nanosecond)
	if (TimeSegment{Start: boundary}).Contains(before, true) {
		t.Fatal("a nanosecond before the start is outside")
	}
	if !(TimeSegment{End: boundary}).Contains(before, false) {
		t.Fatal("a nanosecond before the end is inside")
	}
}
