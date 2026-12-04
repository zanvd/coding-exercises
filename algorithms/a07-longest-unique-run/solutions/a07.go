// Package a07 is A7 — Longest unique run: reference solution.
package a07

// LongestUniqueSubstring returns the length, in characters (runes), of the longest
// substring of s without repeated characters.
//
// Sliding window with a map of each rune's last position: O(n) time, O(min(n, alphabet))
// space.
func LongestUniqueSubstring(s string) int {
	lastSeen := map[rune]int{}
	best, left, pos := 0, 0, 0 // left is the window's first rune position
	for _, r := range s {
		if prev, ok := lastSeen[r]; ok && prev >= left {
			left = prev + 1
		}
		lastSeen[r] = pos
		best = max(best, pos-left+1)
		pos++
	}
	return best
}
