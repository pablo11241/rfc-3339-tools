// Package rfctools parses and validates RFC 3339 timestamps.
//
// RFC 3339 is a profile of ISO 8601 that requires a full date, a "T" (or
// "t") separator, seconds, and either a "Z" or a numeric UTC offset. It
// permits fractional seconds of arbitrary precision. Go's time.Parse with
// time.RFC3339 is close, but it silently accepts offsets outside the range
// RFC 3339 allows (±23:59) and it discards the original offset when you call
// methods like UTC. This package keeps the parsed time.Time and also reports
// the offset that was written, so callers can distinguish "2024-01-01T00:00:00Z"
// from "2024-01-01T01:00:00+01:00" even though they denote the same instant.
package rfctools

import (
	"errors"
	"fmt"
	"time"
)

// Timestamp is a parsed RFC 3339 timestamp.
type Timestamp struct {
	// Time is the instant, normalised to UTC.
	Time time.Time
	// Offset is the offset in seconds east of UTC as written in the input.
	// It is 0 for "Z" and for "+00:00".
	Offset int
	// Fraction is the exact fractional-second digits as written, without
	// the leading dot. It is empty when the input had no fractional part.
	// Keeping the digits (rather than a float) avoids rounding surprises
	// for timestamps with nanosecond precision.
	Fraction string
}

// ErrInvalidTimestamp is returned by Parse when the input is not a valid
// RFC 3339 timestamp. Use errors.Is to test for it; the wrapped error
// describes the specific problem.
var ErrInvalidTimestamp = errors.New("rfc3339: invalid timestamp")

// Parse parses s as an RFC 3339 timestamp. It accepts an uppercase or
// lowercase "T" separator and an uppercase or lowercase "Z". The date must
// be a real calendar date; the time must be a real clock time (so 24:00:00
// and leap seconds are rejected). The offset must be within ±23:59.
func Parse(s string) (Timestamp, error) {
	var zero Timestamp
	if len(s) < len("2006-01-02T15:04:05Z") {
		return zero, fmt.Errorf("%w: too short", ErrInvalidTimestamp)
	}

	// Date and separator.
	year, month, day, err := parseDate(s[:10])
	if err != nil {
		return zero, err
	}
	if c := s[10]; c != 'T' && c != 't' {
		return zero, fmt.Errorf("%w: expected 'T' at position 10", ErrInvalidTimestamp)
	}

	// Time of day, up to the end of the seconds field. We require at least
	// two digits for hour, minute and second.
	if len(s) < 19 {
		return zero, fmt.Errorf("%w: truncated time", ErrInvalidTimestamp)
	}
	hour, err := parseTwoDigits(s[11:13])
	if err != nil {
		return zero, fmt.Errorf("%w: hour: %v", ErrInvalidTimestamp, err)
	}
	if s[13] != ':' {
		return zero, fmt.Errorf("%w: expected ':' at position 13", ErrInvalidTimestamp)
	}
	min, err := parseTwoDigits(s[14:16])
	if err != nil {
		return zero, fmt.Errorf("%w: minute: %v", ErrInvalidTimestamp, err)
	}
	if s[16] != ':' {
		return zero, fmt.Errorf("%w: expected ':' at position 16", ErrInvalidTimestamp)
	}
	sec, err := parseTwoDigits(s[17:19])
	if err != nil {
		return zero, fmt.Errorf("%w: second: %v", ErrInvalidTimestamp, err)
	}
	if hour > 23 {
		return zero, fmt.Errorf("%w: hour %02d out of range", ErrInvalidTimestamp, hour)
	}
	if min > 59 {
		return zero, fmt.Errorf("%w: minute %02d out of range", ErrInvalidTimestamp, min)
	}
	if sec > 59 {
		// RFC 3339 permits 60 for a leap second, but Go's time.Time cannot
		// represent it and the RFC discourages its use. We reject it so that
		// the returned Time is always a real instant.
		return zero, fmt.Errorf("%w: second %02d out of range", ErrInvalidTimestamp, sec)
	}

	// Fractional seconds.
	rest := s[19:]
	fraction := ""
	if len(rest) > 0 && rest[0] == '.' {
		i := 1
		for i < len(rest) && rest[i] >= '0' && rest[i] <= '9' {
			i++
		}
		if i == 1 {
			return zero, fmt.Errorf("%w: fractional part has no digits", ErrInvalidTimestamp)
		}
		fraction = rest[1:i]
		rest = rest[i:]
	}

	// Offset.
	if len(rest) == 0 {
		return zero, fmt.Errorf("%w: missing timezone offset", ErrInvalidTimestamp)
	}
	offset, err := parseOffset(rest)
	if err != nil {
		return zero, err
	}

	// Validate the calendar date now that we know the components are
	// syntactically sound. time.Date normalises out-of-range days (Feb 30
	// becomes Mar 2), so we compare the round-trip.
	t := time.Date(year, time.Month(month), day, hour, min, sec, 0, time.UTC)
	if t.Year() != year || int(t.Month()) != month || t.Day() != day {
		return zero, fmt.Errorf("%w: %04d-%02d-%02d is not a real date", ErrInvalidTimestamp, year, month, day)
	}

	// Apply the fractional part as nanoseconds. RFC 3339 allows arbitrary
	// precision; Go truncates beyond nanoseconds, which is the best we can
	// do without a separate representation.
	if fraction != "" {
		nanos, err := fractionToNanos(fraction)
		if err != nil {
			return zero, fmt.Errorf("%w: %v", ErrInvalidTimestamp, err)
		}
		t = t.Add(time.Duration(nanos))
	}

	// Normalise to UTC so callers always get a comparable instant.
	t = t.Add(-time.Duration(offset) * time.Second).UTC()

	return Timestamp{Time: t, Offset: offset, Fraction: fraction}, nil
}

// parseDate parses a YYYY-MM-DD prefix.
func parseDate(s string) (year, month, day int, err error) {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return 0, 0, 0, fmt.Errorf("%w: malformed date", ErrInvalidTimestamp)
	}
	year, err = parseFourDigits(s[0:4])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("%w: year: %v", ErrInvalidTimestamp, err)
	}
	month, err = parseTwoDigits(s[5:7])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("%w: month: %v", ErrInvalidTimestamp, err)
	}
	day, err = parseTwoDigits(s[8:10])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("%w: day: %v", ErrInvalidTimestamp, err)
	}
	if month < 1 || month > 12 {
		return 0, 0, 0, fmt.Errorf("%w: month %02d out of range", ErrInvalidTimestamp, month)
	}
	if day < 1 || day > 31 {
		return 0, 0, 0, fmt.Errorf("%w: day %02d out of range", ErrInvalidTimestamp, day)
	}
	return year, month, day, nil
}

// parseOffset parses a trailing "Z", "z", or "±HH:MM".
func parseOffset(s string) (int, error) {
	if len(s) == 1 && (s[0] == 'Z' || s[0] == 'z') {
		return 0, nil
	}
	if len(s) != 6 || s[3] != ':' {
		return 0, fmt.Errorf("%w: malformed offset %q", ErrInvalidTimestamp, s)
	}
	var sign int
	switch s[0] {
	case '+':
		sign = 1
	case '-':
		sign = -1
	default:
		return 0, fmt.Errorf("%w: offset sign must be '+' or '-'", ErrInvalidTimestamp)
	}
	hh, err := parseTwoDigits(s[1:3])
	if err != nil {
		return 0, fmt.Errorf("%w: offset hours: %v", ErrInvalidTimestamp, err)
	}
	mm, err := parseTwoDigits(s[4:6])
	if err != nil {
		return 0, fmt.Errorf("%w: offset minutes: %v", ErrInvalidTimestamp, err)
	}
	if hh > 23 {
		return 0, fmt.Errorf("%w: offset hours %02d out of range", ErrInvalidTimestamp, hh)
	}
	if mm > 59 {
		return 0, fmt.Errorf("%w: offset minutes %02d out of range", ErrInvalidTimestamp, mm)
	}
	return sign * (hh*3600 + mm*60), nil
}

// fractionToNanos converts up to 9 fractional digits to nanoseconds. More
// than 9 digits are truncated, mirroring time.Time's nanosecond resolution.
func fractionToNanos(s string) (int, error) {
	if len(s) > 9 {
		s = s[:9]
	}
	for len(s) < 9 {
		s += "0"
	}
	n := 0
	for i := 0; i < 9; i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("non-digit in fractional seconds")
		}
		n = n*10 + int(c-'0')
	}
	return n, nil
}

func parseTwoDigits(s string) (int, error) {
	if len(s) != 2 {
		return 0, fmt.Errorf("expected two digits, got %q", s)
	}
	a, err := digit(s[0])
	if err != nil {
		return 0, err
	}
	b, err := digit(s[1])
	if err != nil {
		return 0, err
	}
	return a*10 + b, nil
}

func parseFourDigits(s string) (int, error) {
	if len(s) != 4 {
		return 0, fmt.Errorf("expected four digits, got %q", s)
	}
	n := 0
	for i := 0; i < 4; i++ {
		d, err := digit(s[i])
		if err != nil {
			return 0, err
		}
		n = n*10 + d
	}
	return n, nil
}

func digit(c byte) (int, error) {
	if c < '0' || c > '9' {
		return 0, fmt.Errorf("not a digit: %q", c)
	}
	return int(c - '0'), nil
}

// Valid reports whether s is a valid RFC 3339 timestamp.
func Valid(s string) bool {
	_, err := Parse(s)
	return err == nil
}
