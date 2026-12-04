// Package c02 is C2 — Log analyzer: reference solution.
package c02

import (
	"cmp"
	"fmt"
	"iter"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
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

var (
	methods = map[string]bool{"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true}
	// time.Parse alone is too lenient: it accepts a one-digit hour and fractional seconds.
	timestampShape = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$`)
	// strconv.Atoi alone accepts a sign.
	digits = regexp.MustCompile(`^[0-9]+$`)
)

// ParseLine parses one log line. It returns false for any malformed line.
func ParseLine(line string) (Request, bool) {
	fields := strings.Fields(line)
	if len(fields) != 5 {
		return Request{}, false
	}
	timestamp, method, path, statusText, durationText := fields[0], fields[1], fields[2], fields[3], fields[4]
	if !methods[method] || !timestampShape.MatchString(timestamp) {
		return Request{}, false
	}
	ts, err := time.Parse("2006-01-02T15:04:05Z", timestamp)
	if err != nil {
		return Request{}, false
	}
	if !digits.MatchString(statusText) {
		return Request{}, false
	}
	status, err := strconv.Atoi(statusText)
	if err != nil || status < 100 || status > 599 {
		return Request{}, false
	}
	msText, ok := strings.CutSuffix(durationText, "ms")
	if !ok || !digits.MatchString(msText) {
		return Request{}, false
	}
	ms, err := strconv.Atoi(msText)
	if err != nil {
		return Request{}, false
	}
	path, _, _ = strings.Cut(path, "?")
	return Request{Time: ts, Method: method, Path: path, Status: status, MS: ms}, true
}

// ReadRequests yields the valid requests in lines lazily, skipping malformed lines.
func ReadRequests(lines iter.Seq[string]) iter.Seq[Request] {
	return func(yield func(Request) bool) {
		for line := range lines {
			if request, ok := ParseLine(line); ok && !yield(request) {
				return
			}
		}
	}
}

// Summarize returns totals, status classes, error rate, p95, the paths of the slowest
// requests and the busiest minute, in a single pass over requests.
func Summarize(requests iter.Seq[Request], slowest int) Summary {
	summary := Summary{ByStatusClass: map[string]int{}, Slowest: []string{}}
	var all []Request
	minutes := map[string]int{}
	for request := range requests {
		all = append(all, request)
		summary.ByStatusClass[fmt.Sprintf("%dxx", request.Status/100)]++
		minutes[request.Time.Format("2006-01-02T15:04")]++
	}
	summary.Total = len(all)
	if summary.Total == 0 {
		return summary
	}

	rate := float64(summary.ByStatusClass["5xx"]) / float64(summary.Total)
	summary.ErrorRate = math.Round(rate*1000) / 1000

	durations := make([]int, len(all))
	for i, request := range all {
		durations[i] = request.MS
	}
	slices.Sort(durations)
	// ⌈0.95 n⌉ in integer arithmetic.
	summary.P95MS = durations[(95*len(durations)+99)/100-1]

	// A stable sort keeps the input order among equal durations.
	slices.SortStableFunc(all, func(a, b Request) int { return cmp.Compare(b.MS, a.MS) })
	for _, request := range all[:min(max(slowest, 0), len(all))] {
		summary.Slowest = append(summary.Slowest, request.Path)
	}

	for minute, count := range minutes {
		best := summary.BusiestMinute
		if count > best.Count || count == best.Count && minute < best.Minute {
			summary.BusiestMinute = MinuteCount{minute, count}
		}
	}
	return summary
}
