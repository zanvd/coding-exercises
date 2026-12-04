package a05

import "testing"

func TestIsBalanced(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"([]{})", true},
		{"([)]", false},
		{"((", false},
		{"", true},
		{"}", false},
		{"print(x[0] + {'a': 1}['a'])", true},
	}
	for _, tt := range tests {
		if got := IsBalanced(tt.s); got != tt.want {
			t.Errorf("IsBalanced(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}
