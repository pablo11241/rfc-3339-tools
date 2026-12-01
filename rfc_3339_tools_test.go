package rfctools

import (
	"errors"
	"testing"
	"time"
)

func TestParseBasicZ(t *testing.T) {
	ts, err := Parse("2024-02-29T12:34:56Z")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := time.Date(2024, 2, 29, 12, 34, 56, 0, time.UTC)
	if !ts.Time.Equal(want) {
		t.Errorf("Time = %v, want %v", ts.Time, want)
	}
	if ts.Offset != 0 {
		t.Errorf("Offset = %d, want 0", ts.Offset)
	}
	if ts.Fraction != "" {
		t.Errorf("Fraction = %q, want empty", ts.Fraction)
	}
}

func TestParseLowercase(t *testing.T) {
	// RFC 3339 explicitly permits lowercase 't' and 'z'.
	ts, err := Parse("2024-01-02t03:04:05z")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	if !ts.Time.Equal(want) {
		t.Errorf("Time = %v, want %v", ts.Time, want)
	}
}

func TestParsePositiveOffset(t *testing.T) {
	ts, err := Parse("2024-01-02T03:04:05+05:30")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ts.Offset != 5*3600+30*60 {
		t.Errorf("Offset = %d, want %d", ts.Offset, 5*3600+30*60)
	}
	want := time.Date(2024, 1, 1, 21, 34, 5, 0, time.UTC)
	if !ts.Time.Equal(want) {
		t.Errorf("Time = %v, want %v", ts.Time, want)
	}
}

func TestParseNegativeOffset(t *testing.T) {
	ts, err := Parse("2024-01-02T03:04:05-08:00")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ts.Offset != -8*3600 {
		t.Errorf("Offset = %d, want %d", ts.Offset, -8*3600)
	}
	want := time.Date(2024, 1, 2, 11, 4, 5, 0, time.UTC)
	if !ts.Time.Equal(want) {
		t.Errorf("Time = %v, want %v", ts.Time, want)
	}
}

func TestParseFractionalSeconds(t *testing.T) {
	ts, err := Parse("2024-01-02T03:04:05.123456789Z")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ts.Fraction != "123456789" {
		t.Errorf("Fraction = %q, want %q", ts.Fraction, "123456789")
	}
	want := time.Date(2024, 1, 2, 3, 4, 5, 123456789, time.UTC)
	if !ts.Time.Equal(want) {
		t.Errorf("Time = %v, want %v", ts.Time, want)
	}
}

func TestParseFractionalSecondsShort(t *testing.T) {
	ts, err := Parse("2024-01-02T03:04:05.5Z")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ts.Fraction != "5" {
		t.Errorf("Fraction = %q, want %q", ts.Fraction, "5")
	}
	want := time.Date(2024, 1, 2, 3, 4, 5, 500000000, time.UTC)
	if !ts.Time.Equal(want) {
		t.Errorf("Time = %v, want %v", ts.Time, want)
	}
}

func TestParseFractionalSecondsTruncated(t *testing.T) {
	// More than nine digits are truncated to nanosecond resolution.
	ts, err := Parse("2024-01-02T03:04:05.1234567899Z")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ts.Fraction != "1234567899" {
		t.Errorf("Fraction = %q, want %q", ts.Fraction, "1234567899")
	}
	want := time.Date(2024, 1, 2, 3, 4, 5, 123456789, time.UTC)
	if !ts.Time.Equal(want) {
		t.Errorf("Time = %v, want %v", ts.Time, want)
	}
}

func TestParseFractionalWithOffset(t *testing.T) {
	ts, err := Parse("2024-06-15T23:59:59.999+02:00")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ts.Offset != 2*3600 {
		t.Errorf("Offset = %d, want %d", ts.Offset, 2*3600)
	}
	if ts.Fraction != "999" {
		t.Errorf("Fraction = %q, want %q", ts.Fraction, "999")
	}
	want := time.Date(2024, 6, 15, 21, 59, 59, 999000000, time.UTC)
	if !ts.Time.Equal(want) {
		t.Errorf("Time = %v, want %v", ts.Time, want)
	}
}

func TestParseRejectsBadInput(t *testing.T) {
	cases := []string{
		"",
		"2024-01-02",
		"2024-01-02T03:04:05",
		"2024-01-02 03:04:05Z",
		"2024-01-02T03:04Z",
		"2024-01-02T03:04:05.Z",
		"2024-01-02T03:04:05+5:30",
		"2024-01-02T03:04:05+05:3",
		"2024-01-02T03:04:05+25:00",
		"2024-01-02T03:04:05+05:60",
		"2024-01-02T24:00:00Z",
		"2024-01-02T03:60:00Z",
		"2024-01-02T03:04:60Z",
		"2023-02-29T00:00:00Z",
		"2024-13-01T00:00:00Z",
		"2024-00-01T00:00:00Z",
		"2024-01-00T00:00:00Z",
		"2024-01-32T00:00:00Z",
		"2024-01-02T03:04:05X",
	}
	for _, c := range cases {
		_, err := Parse(c)
		if err == nil {
			t.Errorf("Parse(%q) = nil error, want error", c)
			continue
		}
		if !errors.Is(err, ErrInvalidTimestamp) {
			t.Errorf("Parse(%q) error = %v, want ErrInvalidTimestamp", c, err)
		}
	}
}

func TestParseLeapYear(t *testing.T) {
	if _, err := Parse("2024-02-29T00:00:00Z"); err != nil {
		t.Errorf("leap day rejected: %v", err)
	}
	if _, err := Parse("2023-02-29T00:00:00Z"); err == nil {
		t.Error("non-leap Feb 29 accepted")
	}
}

func TestValid(t *testing.T) {
	if !Valid("2024-01-02T03:04:05Z") {
		t.Error("Valid rejected a valid timestamp")
	}
	if Valid("not a timestamp") {
		t.Error("Valid accepted garbage")
	}
}

func TestParseOffsetPreserved(t *testing.T) {
	// Two strings denoting the same instant but written with different
	// offsets must be distinguishable via Offset.
	a, err := Parse("2024-01-01T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Parse("2024-01-01T01:00:00+01:00")
	if err != nil {
		t.Fatal(err)
	}
	if !a.Time.Equal(b.Time) {
		t.Errorf("instants differ: %v vs %v", a.Time, b.Time)
	}
	if a.Offset == b.Offset {
		t.Errorf("offsets should differ: %d vs %d", a.Offset, b.Offset)
	}
}
