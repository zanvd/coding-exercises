// Package a01 is A1 — Clean palindrome: reference solution.
package a01

import (
	"unicode"
	"unicode/utf8"
)

// IsPalindrome reports whether s is a palindrome ignoring case and non-alphanumerics.
//
// Two byte offsets move inward one rune at a time, skipping ignored runes, so no cleaned
// copy is built: O(n) time, O(1) extra space.
func IsPalindrome(s string) bool {
	left, right := 0, len(s) // s[left:right] is the part not checked yet
	for left < right {
		l, lsize := utf8.DecodeRuneInString(s[left:right])
		if !isAlnum(l) {
			left += lsize
			continue
		}
		r, rsize := utf8.DecodeLastRuneInString(s[left:right])
		if !isAlnum(r) {
			right -= rsize
			continue
		}
		if unicode.ToLower(l) != unicode.ToLower(r) {
			return false
		}
		left += lsize
		right -= rsize
	}
	return true
}

func isAlnum(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r)
}
