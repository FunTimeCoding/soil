package floats

import "strconv"

func Format(number float64) string {
	return strconv.FormatFloat(number, 'f', -1, 32)
}
