// Package a05 is A5 — Balanced brackets: reference solution.
package a05

// pairs maps each closing bracket to its opener.
var pairs = map[byte]byte{')': '(', ']': '[', '}': '{'}

// IsBalanced reports whether the brackets in s are balanced and properly nested.
//
// One left-to-right scan with a stack: O(n) time, O(n) space.
func IsBalanced(s string) bool {
	var stack []byte
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '(', '[', '{':
			stack = append(stack, c)
		case ')', ']', '}':
			if len(stack) == 0 || stack[len(stack)-1] != pairs[c] {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
	return len(stack) == 0
}
