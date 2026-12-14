package chart

import "fmt"

func percent(value float64) string {
	return fmt.Sprintf("%.0f%%", value)
}
