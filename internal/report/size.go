package report

import "fmt"

// Size formats a file's size in bytes for people.
func Size(n int64) string {
	if n < 999_500 {
		return fmt.Sprintf("%d kB", max(1, (n+500)/1000))
	}
	return fmt.Sprintf("%.1f MB", float64(n)/1e6)
}
