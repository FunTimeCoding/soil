package floats

import (
	"strconv"
	"strings"
)

func Parse(s string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(s), 64)
}
