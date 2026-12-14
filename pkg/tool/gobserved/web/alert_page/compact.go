package alert_page

import (
	"fmt"
	"math"
	"strconv"
)

func compact(value float64) string {
	size := math.Abs(value)

	switch {
	case size >= 1e9:
		return fmt.Sprintf("%.1fG", value/1e9)
	case size >= 1e6:
		return fmt.Sprintf("%.1fM", value/1e6)
	case size >= 1e3:
		return fmt.Sprintf("%.1fk", value/1e3)
	case size >= 10:
		return fmt.Sprintf("%.0f", value)
	default:
		return strconv.FormatFloat(value, 'g', 3, 64)
	}
}
