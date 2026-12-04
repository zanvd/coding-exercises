//go:build suite

package c02

import (
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"strings"
	"testing"
	"time"
)

var suiteT0 = time.Date(2026, 10, 21, 14, 0, 0, 0, time.UTC)

const suiteValid = "2026-10-21T14:03:07Z GET /api/users 200 120ms"

// req builds a request at suiteT0 plus seconds.
func req(seconds int, path string, status, ms int) Request {
	return Request{
		Time:   suiteT0.Add(time.Duration(seconds) * time.Second),
		Method: "GET",
		Path:   path,
		Status: status,
		MS:     ms,
	}
}

func TestSuiteParseLineAcceptsEveryMethod(t *testing.T) {
	for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
		got, ok := ParseLine("2026-10-21T14:03:07Z " + method + " /x 200 1ms")
		if !ok || got.Method != method {
			t.Errorf("ParseLine with %s = (%+v, %v), want that method", method, got, ok)
		}
	}
}

func TestSuiteParseLineRejectsMalformed(t *testing.T) {
	for _, line := range []string{
		// Field count.
		"2026-10-21T14:03:07Z GET /api/users 200",
		"2026-10-21T14:03:07Z GET /api/users 200 120ms extra",
		"2026-10-21T14:03:07Z GET /api/users 200 120 ms",
		"   ",
		// Methods are an exact, upper-case set.
		"2026-10-21T14:03:07Z get /api/users 200 120ms",
		"2026-10-21T14:03:07Z HEAD /api/users 200 120ms",
		"2026-10-21T14:03:07Z OPTIONS /api/users 200 120ms",
		// Timestamps.
		"2026-02-29T14:03:07Z GET /api/users 200 120ms",
		"2026-10-21T25:03:07Z GET /api/users 200 120ms",
		"2026-10-21T14:60:07Z GET /api/users 200 120ms",
		"yesterday GET /api/users 200 120ms",
		// Only the exact YYYY-MM-DDTHH:MM:SSZ shape is accepted.
		"2026-10-21t14:03:07z GET /api/users 200 120ms",
		"2026-1-21T14:03:07Z GET /api/users 200 120ms",
		"2026-10-21T4:03:07Z GET /api/users 200 120ms",
		"2026-10-21T14:03:07 GET /api/users 200 120ms",
		"2026-10-21T14:03:07+00:00 GET /api/users 200 120ms",
		"2026-10-21T14:03:07.5Z GET /api/users 200 120ms",
		"2026-10-21 GET /api/users 200 120ms",
		// Numbers use ASCII digits only.
		"٢٠٢٦-10-21T14:03:07Z GET /api/users 200 120ms",
		"2026-10-21T14:03:07Z GET /api/users ٢٠٠ 120ms",
		"2026-10-21T14:03:07Z GET /api/users 200 ١٢٠ms",
		"2026-10-21T14:03:07Z GET /api/users +200 120ms",
		// Status range and format.
		"2026-10-21T14:03:07Z GET /api/users 99 120ms",
		"2026-10-21T14:03:07Z GET /api/users 600 120ms",
		"2026-10-21T14:03:07Z GET /api/users -200 120ms",
		"2026-10-21T14:03:07Z GET /api/users 2xx 120ms",
		// Durations.
		"2026-10-21T14:03:07Z GET /api/users 200 -5ms",
		"2026-10-21T14:03:07Z GET /api/users 200 5",
		"2026-10-21T14:03:07Z GET /api/users 200 5.5ms",
		"2026-10-21T14:03:07Z GET /api/users 200 ms",
		"2026-10-21T14:03:07Z GET /api/users 200 5s",
		"2026-10-21T14:03:07Z GET /api/users 200 5msms",
	} {
		if got, ok := ParseLine(line); ok {
			t.Errorf("ParseLine(%q) = (%+v, true), want false", line, got)
		}
	}
}

func TestSuiteParseLineBoundaries(t *testing.T) {
	tests := []struct {
		status, ms    string
		wantS, wantMS int
	}{
		{"100", "0ms", 100, 0},
		{"599", "7ms", 599, 7},
		{"302", "1234567ms", 302, 1234567},
	}
	for _, tt := range tests {
		got, ok := ParseLine(fmt.Sprintf("2026-10-21T14:03:07Z GET /x %s %s", tt.status, tt.ms))
		if !ok || got.Status != tt.wantS || got.MS != tt.wantMS {
			t.Errorf("ParseLine with %s %s = (%+v, %v), want status %d and %d ms",
				tt.status, tt.ms, got, ok, tt.wantS, tt.wantMS)
		}
	}
}

func TestSuiteParseLineTimestampIsUTC(t *testing.T) {
	got, ok := ParseLine("2024-02-29T23:59:59Z GET /x 200 1ms")
	want := time.Date(2024, 2, 29, 23, 59, 59, 0, time.UTC)
	if !ok || !got.Time.Equal(want) || got.Time.Location() != time.UTC {
		t.Errorf("ParseLine time = (%v, %v), want %v in UTC", got.Time, ok, want)
	}
}

func TestSuiteParseLineDropsQueryStrings(t *testing.T) {
	tests := []struct{ raw, path string }{
		{"/api/users?", "/api/users"},
		{"/a?b=1?c=2", "/a"},
		{"/search?q=a%20b&page=2", "/search"},
		{"/", "/"},
	}
	for _, tt := range tests {
		got, ok := ParseLine("2026-10-21T14:03:07Z GET " + tt.raw + " 200 1ms")
		if !ok || got.Path != tt.path {
			t.Errorf("ParseLine path %q = (%q, %v), want %q", tt.raw, got.Path, ok, tt.path)
		}
	}
}

func TestSuiteParseLineNeverPanics(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	fields := append(strings.Fields(suiteValid),
		"", "?", "ms", "0", "-1", strings.Repeat("9", 30), "2026-99-99T99:99:99Z", "\x00")
	for range 2000 {
		parts := make([]string, rng.Intn(8))
		for i := range parts {
			parts[i] = fields[rng.Intn(len(fields))]
		}
		line := strings.Join(parts, " ")
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("ParseLine(%q) panicked: %v", line, r)
				}
			}()
			ParseLine(line)
		}()
	}
}

func TestSuiteReadRequestsDoesNotReadAhead(t *testing.T) {
	source := func(yield func(string) bool) {
		for _, line := range []string{suiteValid + "\n", "garbage\n", suiteValid + "\n"} {
			if !yield(line) {
				return
			}
		}
		// Stands in for the rest of a huge file: reaching it means reading ahead.
		t.Error("ReadRequests read ahead of what was asked for")
	}
	seen := 0
	for request := range ReadRequests(source) {
		if request.MS != 120 {
			t.Errorf("request.MS = %d, want 120", request.MS)
		}
		if seen++; seen == 2 {
			break
		}
	}
	if seen != 2 {
		t.Errorf("got %d requests, want 2", seen)
	}
}

func TestSuiteReadRequestsAcceptsLinesWithoutNewlines(t *testing.T) {
	got := slices.Collect(ReadRequests(slices.Values([]string{suiteValid, "bad", suiteValid})))
	if len(got) != 2 {
		t.Errorf("got %d requests, want 2", len(got))
	}
}

func TestSuiteSummarizeEmpty(t *testing.T) {
	s := Summarize(slices.Values([]Request{}), 3)
	if s.Total != 0 || len(s.ByStatusClass) != 0 || s.ErrorRate != 0 || s.P95MS != 0 ||
		len(s.Slowest) != 0 || s.BusiestMinute != (MinuteCount{}) {
		t.Errorf("Summarize(nothing) = %+v, want the zero summary", s)
	}
}

func TestSuiteP95IsNearestRank(t *testing.T) {
	descending := func(n int) []int {
		out := make([]int, n)
		for i := range out {
			out[i] = n - i
		}
		return out
	}
	tests := []struct {
		durations []int
		p95       int
	}{
		{[]int{42}, 42},
		{descending(10), 10}, // ceil(9.5) = 10
		{descending(20), 19}, // ceil(19) = 19
		{descending(21), 20}, // ceil(19.95) = 20
		{descending(100), 95},
		{[]int{5, 1, 5, 1}, 5},
	}
	for _, tt := range tests {
		requests := make([]Request, len(tt.durations))
		for i, ms := range tt.durations {
			requests[i] = req(i, "/", 200, ms)
		}
		if got := Summarize(once(t, slices.Values(requests)), 3).P95MS; got != tt.p95 {
			t.Errorf("P95MS of %v = %d, want %d", tt.durations, got, tt.p95)
		}
	}
}

func TestSuiteSlowestTiesKeepInputOrder(t *testing.T) {
	requests := []Request{req(1, "/z", 200, 50), req(2, "/a", 200, 50), req(3, "/m", 200, 50), req(4, "/b", 200, 10)}
	want := []string{"/z", "/a", "/m"}
	if got := Summarize(once(t, slices.Values(requests)), 3).Slowest; !slices.Equal(got, want) {
		t.Errorf("Slowest = %q, want %q", got, want)
	}
}

func TestSuiteSlowestKeepsRepeatedPaths(t *testing.T) {
	requests := []Request{req(1, "/x", 200, 9), req(2, "/y", 200, 1), req(3, "/x", 200, 8)}
	want := []string{"/x", "/x"}
	if got := Summarize(slices.Values(requests), 2).Slowest; !slices.Equal(got, want) {
		t.Errorf("Slowest = %q, want %q", got, want)
	}
}

func TestSuiteSlowestCountVariants(t *testing.T) {
	requests := []Request{req(1, "/a", 200, 1), req(2, "/b", 200, 3)}
	tests := []struct {
		n    int
		want []string
	}{
		{10, []string{"/b", "/a"}},
		{0, []string{}},
		{3, []string{"/b", "/a"}},
	}
	for _, tt := range tests {
		if got := Summarize(slices.Values(requests), tt.n).Slowest; !slices.Equal(got, tt.want) {
			t.Errorf("Summarize(requests, %d).Slowest = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestSuiteBusiestMinuteTieGoesToTheEarlierMinute(t *testing.T) {
	// The later minute appears first in the input.
	requests := []Request{req(125, "/", 200, 1), req(130, "/", 200, 1), req(5, "/", 200, 1), req(10, "/", 200, 1)}
	want := MinuteCount{"2026-10-21T14:00", 2}
	if got := Summarize(slices.Values(requests), 3).BusiestMinute; got != want {
		t.Errorf("BusiestMinute = %+v, want %+v", got, want)
	}
}

func TestSuiteBusiestMinuteIsZeroPadded(t *testing.T) {
	requests := []Request{{Time: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), Method: "GET", Path: "/", Status: 200, MS: 1}}
	want := MinuteCount{"2026-01-02T03:04", 1}
	if got := Summarize(slices.Values(requests), 3).BusiestMinute; got != want {
		t.Errorf("BusiestMinute = %+v, want %+v", got, want)
	}
}

func TestSuiteStatusClassesAndErrorRate(t *testing.T) {
	statuses := []int{101, 199, 204, 301, 404, 404, 500, 503, 599}
	requests := make([]Request, len(statuses))
	for i, status := range statuses {
		requests[i] = req(i, "/", status, 1)
	}
	s := Summarize(once(t, slices.Values(requests)), 3)
	if want := map[string]int{"1xx": 2, "2xx": 1, "3xx": 1, "4xx": 2, "5xx": 3}; !maps.Equal(s.ByStatusClass, want) {
		t.Errorf("ByStatusClass = %v, want %v", s.ByStatusClass, want)
	}
	if s.ErrorRate != 0.333 { // 4xx is not an error
		t.Errorf("ErrorRate = %v, want 0.333", s.ErrorRate)
	}
}

func TestSuiteErrorRateRounding(t *testing.T) {
	tests := []struct {
		statuses []int
		rate     float64
	}{
		{[]int{500, 200, 200}, 0.333},
		{[]int{500, 500, 200}, 0.667},
		{[]int{404, 200}, 0.0},
		{[]int{500}, 1.0},
	}
	for _, tt := range tests {
		requests := make([]Request, len(tt.statuses))
		for i, status := range tt.statuses {
			requests[i] = req(i, "/", status, 1)
		}
		if got := Summarize(slices.Values(requests), 3).ErrorRate; got != tt.rate {
			t.Errorf("ErrorRate of %v = %v, want %v", tt.statuses, got, tt.rate)
		}
	}
}
