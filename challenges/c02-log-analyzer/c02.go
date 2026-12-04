// Package c02 is C2 — Log analyzer.
//
// Parse HTTP access-log lines into Request values and summarize them.
package c02

import (
	"iter"
	"time"
)

// Request is one parsed log line.
type Request struct {
	Time   time.Time // UTC
	Method string
	Path   string
	Status int
	MS     int
}

// MinuteCount is a minute, formatted YYYY-MM-DDTHH:MM, and how many requests it had.
type MinuteCount struct {
	Minute string
	Count  int
}

// Summary is what Summarize returns. With no requests, Total is 0 and every other field
// is its zero value (nil or empty map and slice).
type Summary struct {
	Total         int
	ByStatusClass map[string]int // "2xx": 6; only the classes present
	ErrorRate     float64        // share of 5xx, rounded to 3 places
	P95MS         int            // nearest-rank 95th percentile of the durations
	Slowest       []string       // paths of the slowest requests; ties keep input order
	BusiestMinute MinuteCount    // ties go to the earlier minute
}

// ParseLine parses one log line. It returns false for any malformed line.
func ParseLine(line string) (Request, bool) {
	panic("implement ParseLine")
}

// ReadRequests yields the valid requests in lines lazily, skipping malformed lines.
func ReadRequests(lines iter.Seq[string]) iter.Seq[Request] {
	panic("implement ReadRequests")
}

// Summarize returns totals, status classes, error rate, p95, the paths of the slowest
// requests and the busiest minute, in a single pass over requests.
func Summarize(requests iter.Seq[Request], slowest int) Summary {
	panic("implement Summarize")
}
