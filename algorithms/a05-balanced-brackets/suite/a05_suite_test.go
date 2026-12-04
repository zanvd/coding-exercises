//go:build suite

package a05

import (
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
		// Closers with an empty stack.
		{")", false},
		{"]", false},
		{"a)b", false},
		{"())", false},
		// Counting alone is not enough: order matters.
		{")(", false},
		{"())(", false},
		{"][", false},
		// Mismatched types.
		{"(]", false},
		{"{)", false},
		{"[}", false},
		{"[(])", false},
		// Unclosed openers after a balanced prefix.
		{"()(", false},
		{"{[]", false},
		{"(((())", false},
		// Nested and sequential.
		{"{[()()]}", true},
		{"()[]{}", true},
		{"((()))", true},
		// No brackets at all, and characters that look like brackets but aren't.
		{"hello world", true},
		{"<(>)", true},
		{"<<", true},
		{"if (a < b) { x[i] = '>'; }", true},
		// Multi-byte characters are ignored whole, whatever bytes they contain.
		{"(é)", true},
		{"日本(語[]){}", true},
		{"(日本]", false},
	}
	for _, tt := range tests {
		if got := IsBalanced(tt.s); got != tt.want {
			t.Errorf("IsBalanced(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestSuiteDeepNesting(t *testing.T) {
	const depth = 100_000
	opening := strings.Repeat("([{", depth)
	if s := opening + strings.Repeat("}])", depth); !IsBalanced(s) {
		t.Error("IsBalanced of deeply nested balanced input = false, want true")
	}
	if s := opening + strings.Repeat("}])", depth-1) + "})]"; IsBalanced(s) {
		t.Error("IsBalanced of deeply nested input with a mismatch at the end = true, want false")
	}
}

func TestSuiteLargeInputIsFast(t *testing.T) {
	// Repeatedly deleting "()" pairs from the string is O(n^2) on deep nesting.
	const depth = 250_000
	s := strings.Repeat("(", depth) + "[x]" + strings.Repeat(")", depth)
	started := time.Now()
	got := IsBalanced(s)
	elapsed := time.Since(started)
	if !got {
		t.Fatal("IsBalanced = false, want true")
	}
	if elapsed >= timeLimit {
		t.Errorf("took %v - aim for one O(n) pass", elapsed)
	}
}
