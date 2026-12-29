package parameter_propagation

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

func testEntry(name string) bool {
	return slices.ContainsFunc(
		[]string{"Test", "Benchmark", "Fuzz", "Example"},
		func(prefix string) bool {
			rest, okay := strings.CutPrefix(name, prefix)

			if !okay {
				return false
			}

			first, _ := utf8.DecodeRuneInString(rest)

			return rest == "" || !unicode.IsLower(first)
		},
	)
}
