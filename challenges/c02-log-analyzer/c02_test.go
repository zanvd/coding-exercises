package c02

import (
	"iter"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"
)

const log = `2026-10-21T14:03:07Z GET /api/users 200 120ms
2026-10-21T14:03:15Z POST /api/orders 201 340ms
2026-10-21T14:03:59Z GET /api/users?id=7 404 15ms
this line is garbage
2026-10-21T14:04:02Z GET /health 200 2ms
2026-10-21T14:04:30Z DELETE /api/orders/9 500 910ms
2026-10-21T14:04:31Z GET /api/users 200 95ms
2026-10-21T14:04:45Z PATCH /api/users/7 200 340ms
2026-10-21T14:05:00Z FETCH /api/users 200 10ms
2026-10-21T14:05:01Z GET /api/report 503 1200ms
2026-10-21T14:05:09Z GET /api/users 200 abcms

2026-10-21T14:05:30Z GET /api/users 200 80ms
`

// once wraps seq so that a second pass over it fails the test, like a Python generator
// that can only be consumed once.
func once[T any](t *testing.T, seq iter.Seq[T]) iter.Seq[T] {
	used := false
	return func(yield func(T) bool) {
		if used {
			t.Error("the sequence was iterated more than once")
			return
		}
		used = true
		seq(yield)
	}
}

func TestParseLineValid(t *testing.T) {
	got, ok := ParseLine("2026-10-21T14:03:59Z GET /api/users?id=7 404 15ms")
	want := Request{
		Time:   time.Date(2026, 10, 21, 14, 3, 59, 0, time.UTC),
		Method: "GET",
		Path:   "/api/users",
		Status: 404,
		MS:     15,
	}
	if !ok || !got.Time.Equal(want.Time) || got.Method != want.Method || got.Path != want.Path ||
		got.Status != want.Status || got.MS != want.MS {
		t.Errorf("ParseLine = (%+v, %v), want (%+v, true)", got, ok, want)
	}
}

func TestParseLineRejectsMalformed(t *testing.T) {
	for _, line := range []string{
		"this line is garbage",
		"",
		"2026-10-21T14:05:00Z FETCH /api/users 200 10ms", // unknown method
		"2026-10-21T14:05:09Z GET /api/users 200 abcms",  // bad duration
		"2026-13-45T14:05:09Z GET /api/users 200 5ms",    // impossible date
		"2026-10-21T14:05:09Z GET /api/users 999 5ms",    // bad status
	} {
		if got, ok := ParseLine(line); ok {
			t.Errorf("ParseLine(%q) = (%+v, true), want false", line, got)
		}
	}
}

func TestReadRequestsIsLazyAndSkipsBadLines(t *testing.T) {
	// strings.Lines yields the lines with their "\n", like a file's lines.
	next, stop := iter.Pull(ReadRequests(strings.Lines(log)))
	defer stop()
	first, ok := next()
	if !ok || first.Path != "/api/users" || first.MS != 120 {
		t.Fatalf("first request = (%+v, %v), want /api/users with 120 ms", first, ok)
	}
	rest := 0
	for _, ok := next(); ok; _, ok = next() {
		rest++
	}
	if rest != 8 { // 9 valid lines in total
		t.Errorf("got %d more requests, want 8", rest)
	}
}

func TestSummarize(t *testing.T) {
	s := Summarize(once(t, ReadRequests(strings.Lines(log))), 3)
	if s.Total != 9 {
		t.Errorf("Total = %d, want 9", s.Total)
	}
	if want := map[string]int{"2xx": 6, "4xx": 1, "5xx": 2}; !maps.Equal(s.ByStatusClass, want) {
		t.Errorf("ByStatusClass = %v, want %v", s.ByStatusClass, want)
	}
	if s.ErrorRate != 0.222 {
		t.Errorf("ErrorRate = %v, want 0.222", s.ErrorRate)
	}
	if s.P95MS != 1200 {
		t.Errorf("P95MS = %d, want 1200", s.P95MS)
	}
	if want := []string{"/api/report", "/api/orders/9", "/api/orders"}; !slices.Equal(s.Slowest, want) {
		t.Errorf("Slowest = %q, want %q", s.Slowest, want)
	}
	if want := (MinuteCount{"2026-10-21T14:04", 4}); s.BusiestMinute != want {
		t.Errorf("BusiestMinute = %+v, want %+v", s.BusiestMinute, want)
	}
}

func TestSummarizeEmpty(t *testing.T) {
	s := Summarize(once(t, slices.Values([]Request{})), 3)
	if s.Total != 0 || s.P95MS != 0 || s.BusiestMinute != (MinuteCount{}) {
		t.Errorf("Summarize(nothing) = %+v, want Total 0, P95MS 0 and no busiest minute", s)
	}
}
