//go:build suite

package a07

import (
	"math/rand"
	"strings"
	"testing"
	"time"
)

const suiteTimeLimit = time.Second

func TestSuiteEdgeCases(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{"a", 1},
		{"abcdef", 6},
		{"aab", 2},
		{"cdd", 2},
		{"abcb", 3},
		{"anviaj", 5},
		// The left edge must never move backwards.
		{"tmmzuxt", 5},
		{"abcbda", 4},
		// Every character counts, including spaces and case.
		{"a b c", 3},
		{"aA", 2},
		{"  ", 1},
		// Characters are runes, not bytes.
		{"😀😀a😀", 2},
		{"日本語日", 3},
		{"éeé", 2},
	}
	for _, tt := range tests {
		if got := LongestUniqueSubstring(tt.s); got != tt.want {
			t.Errorf("LongestUniqueSubstring(%q) = %d, want %d", tt.s, got, tt.want)
		}
	}
}

func TestSuiteRandomStringsMatchBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for range 500 {
		var b strings.Builder
		for range rng.Intn(21) {
			b.WriteByte("abcde"[rng.Intn(5)])
		}
		s := b.String()
		if got, want := LongestUniqueSubstring(s), suiteBruteForce(s); got != want {
			t.Errorf("LongestUniqueSubstring(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestSuiteWideWindowIsFast(t *testing.T) {
	// Scanning the current window for each new character is O(n * window).
	const distinct = 300_000
	var runes []rune
	for range 2 {
		for i := range distinct {
			r := rune(i)
			if r >= 0xD800 { // skip the surrogate range, which is not valid in a string
				r += 0x800
			}
			runes = append(runes, r)
		}
	}
	s := string(runes)
	started := time.Now()
	got := LongestUniqueSubstring(s)
	elapsed := time.Since(started)
	if got != distinct {
		t.Fatalf("LongestUniqueSubstring = %d, want %d", got, distinct)
	}
	if elapsed >= suiteTimeLimit {
		t.Errorf("took %v - aim for O(n)", elapsed)
	}
}

func suiteBruteForce(s string) int {
	runes := []rune(s)
	best := 0
	for i := range runes {
		seen := map[rune]bool{}
		for j := i; j < len(runes) && !seen[runes[j]]; j++ {
			seen[runes[j]] = true
			best = max(best, j-i+1)
		}
	}
	return best
}
