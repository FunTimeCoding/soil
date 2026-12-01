package channel_page

import (
	"strings"
	"unicode"
)

func initials(name string) string {
	var result []rune

	for _, word := range strings.Fields(name) {
		for _, r := range word {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				result = append(result, unicode.ToUpper(r))

				break
			}
		}

		if len(result) == 3 {
			break
		}
	}

	return string(result)
}
