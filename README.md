# rfc-3339-tools

Parses and validates RFC 3339 timestamps, including fractional seconds and
numeric timezone offsets.

```go
package main

import (
	"fmt"

	rfctools "github.com/example/rfc-3339-tools"
)

func main() {
	ts, err := rfctools.Parse("2024-01-02T03:04:05.123+05:30")
	if err != nil {
		panic(err)
	}
	fmt.Println(ts.Time.UTC()) // 2024-01-01 21:34:05.123 +0000 UTC
	fmt.Println(ts.Offset)      // 19800
	fmt.Println(ts.Fraction)    // 123

	fmt.Println(rfctools.Valid("2024-01-02T03:04:05Z")) // true
}
```

## Why this exists

`time.Parse(time.RFC3339, s)` is almost what you want, but it loses the offset
that was written. After parsing, `t.Format(time.RFC3339)` may produce a
different string than the input even though both denote the same instant. That
matters when you are echoing a timestamp back to a client, storing it in a log,
or comparing the textual form of two records. This package returns the offset
as an integer alongside the instant, so you can reconstruct the original
rendering or simply assert that a producer used the offset you expected.

The trade-off is that `Timestamp.Time` is normalised to UTC. If you need the
local wall-clock fields as written, add `Offset` back yourself; the package
does not carry a `time.Location` because building one for an arbitrary offset
is more machinery than this problem needs.

## The awkward edge

Fractional seconds are kept as the exact digit string you wrote, in
`Timestamp.Fraction`, while `Timestamp.Time` truncates to nanoseconds. So
`"2024-01-02T03:04:05.1234567899Z"` reports `Fraction == "1234567899"` but a
`Time` whose nanosecond field is `123456789`. If you need the full precision,
use `Fraction`; if you need arithmetic, use `Time`.

## API

- `Parse(s string) (Timestamp, error)` parses a timestamp. Errors wrap
  `ErrInvalidTimestamp`, so `errors.Is(err, rfctools.ErrInvalidTimestamp)`
  works.
- `Valid(s string) bool` reports whether `s` parses.
- `Timestamp` has three fields: `Time time.Time`, `Offset int` (seconds east
  of UTC, as written), and `Fraction string` (digits after the dot, or `""`).

Accepted inputs follow RFC 3339: a full date, `T` or `t`, seconds, an optional
fractional part, and either `Z`/`z` or a `±HH:MM` offset. Leap seconds (`:60`)
and `24:00:00` are rejected because `time.Time` cannot represent them
faithfully.
