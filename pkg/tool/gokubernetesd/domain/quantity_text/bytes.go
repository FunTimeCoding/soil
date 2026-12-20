package quantity_text

import "fmt"

func Bytes(n int) string {
	switch {
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}
