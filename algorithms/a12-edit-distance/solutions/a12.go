// Package a12 is A12 — Edit distance: reference solution.
package a12

import "unicode/utf8"

// EditDistance returns the Levenshtein distance between a and b, counting runes.
//
// One-row dynamic programming over the longer string: O(n × m) time, O(min(n, m)) space.
func EditDistance(a, b string) int {
	if utf8.RuneCountInString(a) < utf8.RuneCountInString(b) {
		a, b = b, a
	}

	// b is the shorter string, so the row has len(shorter) + 1 entries.
	shorter := []rune(b)
	row := make([]int, len(shorter)+1)
	for j := range row {
		row[j] = j
	}
	i := 0
	for _, ra := range a {
		i++
		diag := row[0] // the previous row's entry one column to the left
		row[0] = i
		for j, rb := range shorter {
			up := row[j+1]
			if ra == rb {
				row[j+1] = diag
			} else {
				row[j+1] = 1 + min(diag, up, row[j])
			}
			diag = up
		}
	}
	return row[len(shorter)]
}
