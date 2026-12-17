package time_utils

import (
	"cmp"
	"time"
)

var (
	zero = time.Time{}
)

func newDirectionalTime(t time.Time, forward bool) directionalTime {
	if forward {
		return directionalTime{Time: t, forward: 1}
	}
	return directionalTime{Time: t, forward: -1}
}

type directionalTime struct {
	time.Time
	forward int
}

func (d directionalTime) lt(o directionalTime) bool {
	return d.compare(o) < 0
}

func (d directionalTime) lte(o directionalTime) bool {
	return d.compare(o) <= 0
}

func (d directionalTime) gt(o directionalTime) bool {
	return d.compare(o) > 0
}

func (d directionalTime) gte(o directionalTime) bool {
	return d.compare(o) >= 0
}

func (d directionalTime) compare(o directionalTime) int {
	if di, oi := d.infinity(), o.infinity(); di != 0 || oi != 0 {
		return cmp.Compare(di, oi)
	}
	return d.Time.Compare(o.Time)
}

// infinity is the zero time's direction, else 0.
func (d directionalTime) infinity() int {
	if d.Time.IsZero() {
		return d.forward
	}
	return 0
}

func TimeBetweenInclusive(now time.Time, startTime time.Time, endTime time.Time) bool {
	now = now.UTC()
	startTime = startTime.UTC()
	endTime = endTime.UTC()
	return greaterThanEqualStart(now, startTime) && lessThanEqualEnd(now, endTime)
}

func TimeBetweenExclusive(now time.Time, startTime time.Time, endTime time.Time) bool {
	now = now.UTC()
	startTime = startTime.UTC()
	endTime = endTime.UTC()
	return greaterThanStart(now, startTime) && lessThanEnd(now, endTime)
}

func Compare(a time.Time, b time.Time) bool {
	return a.UTC() == b.UTC()
}

func PtrCompare(a *time.Time, b *time.Time) bool {
	if a == nil {
		a = Zero()
	}
	if b == nil {
		b = Zero()
	}
	return *a == *b
}

func IsZero(a *time.Time) bool {
	return a == nil || a.IsZero()
}

func Zero() *time.Time {
	z := zero
	return &z
}

func PtrTo(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func Copy(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	return PtrTo(t.UTC())
}

func lessThanEnd(toTest time.Time, endTime time.Time) bool {
	if endTime.IsZero() {
		return true
	}
	return toTest.Before(endTime)
}

func lessThanEqualEnd(toTest time.Time, endTime time.Time) bool {
	if endTime.IsZero() {
		return true
	}
	return !toTest.After(endTime)
}

func lessThanStart(toTest time.Time, startTime time.Time) bool {
	return toTest.Before(startTime)
}

func lessThanEqualStart(toTest time.Time, startTime time.Time) bool {
	return !toTest.After(startTime)
}

func greaterThanEnd(toTest time.Time, endTime time.Time) bool {
	if endTime.IsZero() {
		return false
	}
	return toTest.After(endTime)
}

func greaterThanEqualEnd(toTest time.Time, endTime time.Time) bool {
	if endTime.IsZero() {
		return toTest.IsZero()
	}
	return !toTest.Before(endTime)
}

func greaterThanStart(toTest time.Time, startTime time.Time) bool {
	return toTest.After(startTime)
}

func greaterThanEqualStart(toTest time.Time, startTime time.Time) bool {
	return !toTest.Before(startTime)
}
