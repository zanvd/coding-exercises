//go:build suite

package a12

import (
	"math/rand/v2"
	"runtime"
	"strings"
	"testing"
	"time"
)

const suiteTimeLimit = 2 * time.Second

func fullTable(a, b []rune) int {
	table := make([][]int, len(a)+1)
	for i := range table {
		table[i] = make([]int, len(b)+1)
		for j := range table[i] {
			switch {
			case i == 0 || j == 0:
				table[i][j] = i + j
			case a[i-1] == b[j-1]:
				table[i][j] = table[i-1][j-1]
			default:
				table[i][j] = 1 + min(table[i-1][j-1], table[i-1][j], table[i][j-1])
			}
		}
	}
	return table[len(a)][len(b)]
}

func TestSuiteEdgeCases(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"abc", "", 3},
		{"a", "b", 1},
		{"a", "A", 1},
		// A swap of neighbours costs two edits, not one.
		{"ab", "ba", 2},
		{"abc", "abcdef", 3},
		{"xyzabc", "abc", 3},
		{"abc", "axc", 1},
		{"sunday", "saturday", 3},
		{"flaw", "lawn", 2},
		// Multi-byte runes count as one character each, not one per byte.
		{"é", "e", 1},
		{"日本語", "日本", 1},
		{"日本語", "日本人", 1},
		{"aéb", "a日b", 1},
	}
	for _, tt := range tests {
		if got := EditDistance(tt.a, tt.b); got != tt.want {
			t.Errorf("EditDistance(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestSuiteRandomPairsMatchFullTable(t *testing.T) {
	rng := rand.New(rand.NewPCG(12, 0))
	randomString := func() string {
		s := make([]byte, rng.IntN(11))
		for i := range s {
			s[i] = "abc"[rng.IntN(3)]
		}
		return string(s)
	}
	for range 300 {
		a, b := randomString(), randomString()
		want := fullTable([]rune(a), []rune(b))
		if got := EditDistance(a, b); got != want {
			t.Errorf("EditDistance(%q, %q) = %d, want %d", a, b, got, want)
		}
		if got := EditDistance(b, a); got != want {
			t.Errorf("EditDistance(%q, %q) = %d, want %d", b, a, got, want)
		}
	}
}

func TestSuiteMemoryGrowsWithTheShorterString(t *testing.T) {
	long, short := strings.Repeat("x", 50_000), "abcde"
	tests := []struct {
		name string
		a, b string
	}{
		{"long-short", long, short},
		{"short-long", short, long},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			got := EditDistance(tt.a, tt.b)
			runtime.ReadMemStats(&after)
			if got != 50_000 {
				t.Fatalf("EditDistance = %d, want 50000", got)
			}
			if allocated := after.TotalAlloc - before.TotalAlloc; allocated >= 64*1024 {
				t.Errorf("allocated %d bytes - keep one row over the shorter string", allocated)
			}
		})
	}
}

func TestSuiteLongerStringsAreFast(t *testing.T) {
	a, b := strings.Repeat("ab", 500), strings.Repeat("ba", 500)
	started := time.Now()
	got := EditDistance(a, b)
	elapsed := time.Since(started)
	if got != 2 {
		t.Errorf("EditDistance = %d, want 2", got)
	}
	if elapsed >= suiteTimeLimit {
		t.Errorf("took %v - use O(min(n, m)) memory and a tight loop", elapsed)
	}
}
