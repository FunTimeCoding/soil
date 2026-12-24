package floats

import (
	"strconv"
	"strings"
)

func ParseFallback(
	f string,
	fallback float64,
) float64 {
	if result, e := strconv.ParseFloat(strings.TrimSpace(f), 64); e == nil {
		return result
	}

	return fallback
}
