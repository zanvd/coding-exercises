//go:build suite

package a01

import (
	"runtime"
	"strings"
	"testing"
	"time"
)

const timeLimit = time.Second

func TestSuiteEdgeCases(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"a", true},
		{"ab", false},
		{"Aa", true},
		{"AbBa", true},
		// Digits count as alphanumeric, so they can't be skipped.
		{"a1", false},
		{"1a2", false},
		{"12321", true},
		{"1b1", true},
		// Lopsided punctuation: the indices skip different amounts on each side.
		{"a.", true},
		{".a", true},
		{"!!a!!!", true},
		{",,a,b,,,a", true},
		{",,a,b,,,c", false},
		{"Was it a car or a cat I saw?", true},
		{"ab-ba!", true},
		{"ab-ca", false},
		// Only non-alphanumerics: the skip loops must stay in bounds.
		{"!", true},
		{"  \t\n ", true},
		{"_-_", true},
		// Multi-byte runes are compared whole, not byte by byte.
		{"é", true},
		{"éa", false},
		{"aé", false},
		{"Ésé", true},
		{"日本日", true},
		{"日本", false},
	}
	for _, tt := range tests {
		if got := IsPalindrome(tt.s); got != tt.want {
			t.Errorf("IsPalindrome(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestSuiteMismatchInTheMiddle(t *testing.T) {
	s := strings.Repeat("a", 500) + "bc" + strings.Repeat("a", 500)
	if IsPalindrome(s) {
		t.Errorf("IsPalindrome(%q) = true, want false", s)
	}
}

func TestSuiteNoCleanedCopyIsBuilt(t *testing.T) {
	s := strings.Repeat("Ab, c!", 50_000) + strings.Repeat("c, bA", 50_000)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	got := IsPalindrome(s)
	runtime.ReadMemStats(&after)
	if !got {
		t.Fatal("IsPalindrome = false, want true")
	}
	if allocated := after.TotalAlloc - before.TotalAlloc; allocated >= 64*1024 {
		t.Errorf("allocated %d bytes for a %d-byte input - compare in place instead of building a cleaned or "+
			"reversed copy", allocated, len(s))
	}
}

func TestSuiteLargeInputIsFast(t *testing.T) {
	half := strings.Repeat("Ab, c! 1", 125_000)
	s := half + reverse(half)
	started := time.Now()
	got := IsPalindrome(s)
	elapsed := time.Since(started)
	if !got {
		t.Fatal("IsPalindrome = false, want true")
	}
	if elapsed >= timeLimit {
		t.Errorf("took %v - aim for O(n)", elapsed)
	}
}

// reverse returns s with its bytes reversed. The tests only reverse ASCII.
func reverse(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}
