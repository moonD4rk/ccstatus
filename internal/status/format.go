package status

import (
	"fmt"
	"math"
	"strconv"
)

// FormatTokens formats a token count into a human-readable string.
// Examples: 500 -> "500", 1500 -> "1.5k", 1200000 -> "1.2M".
// Rounding is applied before the unit is chosen, so values just under a boundary
// (e.g. 999_950) read as "1.0M" rather than a stale "1000.0k".
func FormatTokens(count int) string {
	switch {
	case count >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(count)/1_000_000)
	case count >= 1000:
		// Round to the 0.1k that %.1f will display; if it reaches 1000.0k, promote to M.
		if math.Round(float64(count)/100)/10 >= 1000 {
			return fmt.Sprintf("%.1fM", float64(count)/1_000_000)
		}
		return fmt.Sprintf("%.1fk", float64(count)/1000)
	default:
		return strconv.Itoa(count)
	}
}
