// Package calc is the SFOS L3 live-check fixture. Sum skips the first
// number, so TestSum fails until the check's deterministic agent applies
// the fix (internal/l3check).
package calc

// Sum adds the numbers in xs.
func Sum(xs []int) int {
	total := 0
	for i := 1; i < len(xs); i++ {
		total += xs[i]
	}
	return total
}
