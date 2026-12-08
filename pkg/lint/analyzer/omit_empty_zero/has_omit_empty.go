package omit_empty_zero

import "slices"

import "strings"

func hasOmitEmpty(tag string) bool {
	options := strings.Split(tag, ",")

	return slices.Contains(options[1:], "omitempty")
}
